package alert

import (
	"testing"

	"3dprint-tray/internal/config"
	"3dprint-tray/internal/prusalink"
	"3dprint-tray/internal/pushover"
)

func snap(state, job, msg string) prusalink.Snapshot {
	id := 0
	if job != "" {
		id = 7
	}
	return prusalink.Snapshot{Online: true, State: state, JobName: job, JobID: id, PrinterMessage: msg}
}

func wantNone(t *testing.T, ev []Event) {
	t.Helper()
	if len(ev) != 0 {
		t.Fatalf("ventet ingen varsel, fikk %+v", ev)
	}
}

func wantOne(t *testing.T, ev []Event, kind Kind, job, detail string) {
	t.Helper()
	if len(ev) != 1 {
		t.Fatalf("ventet ett varsel, fikk %+v", ev)
	}
	if ev[0].Kind != kind || ev[0].JobName != job || ev[0].Detail != detail {
		t.Fatalf("varsel %+v", ev[0])
	}
}

func TestWatchPrintFinished(t *testing.T) {
	var w Watch
	wantNone(t, w.Observe(snap("IDLE", "", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantOne(t, w.Observe(snap("FINISHED", "", "")), KindFinished, "del.bgcode", "")
	wantNone(t, w.Observe(snap("FINISHED", "", "")))
	wantNone(t, w.Observe(snap("IDLE", "", "")))
	wantNone(t, w.Observe(snap("FINISHED", "", "")))
}

func TestWatchIgnoresStartupAndOwnJobs(t *testing.T) {
	var w Watch
	w.MuteNextFinish()
	wantNone(t, w.Observe(snap("FINISHED", "del.bgcode", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantOne(t, w.Observe(snap("FINISHED", "del.bgcode", "")), KindFinished, "del.bgcode", "")

	var own Watch
	wantNone(t, own.Observe(snap("IDLE", "", "")))
	own.MuteNextFinish()
	wantNone(t, own.Observe(snap("PRINTING", prusalink.PreheatFilename, "")))
	wantNone(t, own.Observe(snap("FINISHED", "", "")))
	wantNone(t, own.Observe(snap("PRINTING", "usb/"+prusalink.HeatOffFilename, "")))
	wantNone(t, own.Observe(snap("FINISHED", prusalink.HeatOffFilename, "")))

	var busy Watch
	wantNone(t, busy.Observe(snap("PRINTING", "del.bgcode", "")))
	busy.MuteNextFinish()
	wantOne(t, busy.Observe(snap("FINISHED", "del.bgcode", "")), KindFinished, "del.bgcode", "")
}

func TestWatchAttentionAndError(t *testing.T) {
	var w Watch
	wantNone(t, w.Observe(snap("IDLE", "", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "OK")))
	wantOne(t, w.Observe(snap("ATTENTION", "del.bgcode", "Filament runout")), KindAttention, "del.bgcode", "Filament runout")
	wantNone(t, w.Observe(snap("ATTENTION", "del.bgcode", "Filament runout")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "Filament runout")))
	wantOne(t, w.Observe(snap("PRINTING", "del.bgcode", "Filament stuck")), KindAttention, "del.bgcode", "Filament stuck")
	wantNone(t, w.Observe(snap("ATTENTION", "del.bgcode", "Filament stuck")))
	wantOne(t, w.Observe(snap("ERROR", "del.bgcode", "Thermal runaway")), KindError, "del.bgcode", "Thermal runaway")
}

func TestWatchPause(t *testing.T) {
	var w Watch
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantNone(t, w.Observe(snap("PAUSED", "del.bgcode", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantOne(t, w.Observe(snap("PAUSED", "del.bgcode", "Fan error")), KindAttention, "del.bgcode", "Fan error")

	var own Watch
	wantNone(t, own.Observe(snap("PRINTING", "del.bgcode", "")))
	own.MuteNextPause()
	wantNone(t, own.Observe(snap("PAUSED", "del.bgcode", "")))
	wantNone(t, own.Observe(snap("PAUSED", "del.bgcode", "Paused")))
	wantOne(t, own.Observe(snap("PAUSED", "del.bgcode", "Filament runout")), KindAttention, "del.bgcode", "Filament runout")
}

func TestWatchOfflineKeepsTheJob(t *testing.T) {
	var w Watch
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantNone(t, w.Observe(prusalink.Snapshot{Online: false, State: "PRINTING", Err: "nede"}))
	wantOne(t, w.Observe(snap("FINISHED", "del.bgcode", "OK")), KindFinished, "del.bgcode", "")
}

func TestWatchStoppedClearsPreheatMute(t *testing.T) {
	var w Watch
	wantNone(t, w.Observe(snap("IDLE", "", "")))
	w.MuteNextFinish()
	wantNone(t, w.Observe(snap("PRINTING", prusalink.PreheatFilename, "")))
	wantNone(t, w.Observe(snap("STOPPED", "", "")))
	wantNone(t, w.Observe(snap("PRINTING", "del.bgcode", "")))
	wantOne(t, w.Observe(snap("FINISHED", "del.bgcode", "")), KindFinished, "del.bgcode", "")
}

func TestFormat(t *testing.T) {
	cfg := config.Config{Title: "MK4S", IP: "192.168.1.34"}
	done := Format(cfg, Event{Kind: KindFinished, JobName: "del.bgcode"})
	if done.Title != "MK4S" || done.Message != "Print ferdig: del.bgcode" || done.Priority != 0 {
		t.Fatalf("%+v", done)
	}
	if done.URL != "http://192.168.1.34/" || done.URLTitle != "PrusaLink" {
		t.Fatalf("%+v", done)
	}
	need := Format(cfg, Event{Kind: KindAttention, JobName: "del.bgcode", Detail: "Filament runout"})
	if need.Message != "Trenger tilsyn: Filament runout (del.bgcode)" || need.Priority != pushover.PriorityHigh {
		t.Fatalf("%+v", need)
	}
	fail := Format(cfg, Event{Kind: KindError})
	if fail.Message != "Feil." || fail.Priority != pushover.PriorityHigh {
		t.Fatalf("%+v", fail)
	}
	testMsg := Format(cfg, Event{Kind: KindTest})
	if testMsg.Message != "Testvarsel. Pushover er koblet til." || testMsg.Priority != 0 {
		t.Fatalf("%+v", testMsg)
	}
}
