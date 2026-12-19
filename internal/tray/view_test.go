package tray

import (
	"strings"
	"testing"

	"3dprint-tray/internal/config"
	"3dprint-tray/internal/prusalink"
)

func TestBuildViewIdleCold(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85}
	s := prusalink.Snapshot{
		Online: true, State: "IDLE", HasTemps: true,
		TempNozzle: 25, TargetNozzle: 0, TempBed: 23, TargetBed: 0,
	}
	v := buildView(cfg, s, "", false, false)
	if v.kind != kindIdle {
		t.Fatalf("kind %d", v.kind)
	}
	if line(v, idState).text != "Klar" {
		t.Fatalf("state %q", line(v, idState).text)
	}
	if line(v, idPreheat).disabled {
		t.Fatal("preheat should be enabled")
	}
	if !line(v, idHeatOff).disabled {
		t.Fatal("heat off should be disabled while cold")
	}
	if !line(v, idCancel).disabled {
		t.Fatal("cancel should be disabled")
	}
	if !strings.Contains(line(v, idPreheat).text, "230 / 85") {
		t.Fatal(line(v, idPreheat).text)
	}
	if line(v, idTestPush).text != "" {
		t.Fatal("pushover test should stay hidden without keys")
	}
	if line(v, idPowerOn).text != "" || line(v, idPowerOff).text != "" {
		t.Fatal("power controls should stay hidden without Home Assistant")
	}
	if line(v, idAutostart).text != "Start med Windows" || line(v, idAutostart).checked {
		t.Fatalf("autostart %+v", line(v, idAutostart))
	}
	if topLine(v, idAutostart).text != "" || topLine(v, idTestPush).text != "" {
		t.Fatal("setup items should stay in the Oppsett submenu")
	}
	if line(v, idSetup).text != "Oppsett" || len(line(v, idSetup).children) != 1 {
		t.Fatalf("setup %+v", line(v, idSetup))
	}
}

func TestAutostartMenuChecked(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85}
	v := buildView(cfg, prusalink.Snapshot{Online: true, State: "IDLE"}, "", false, true)
	got := line(v, idAutostart)
	if got.text != "Start med Windows" || !got.checked || got.disabled {
		t.Fatalf("%+v", got)
	}
}

func TestPowerOnMenu(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85, HAURL: "http://ha.local:8123", HAToken: "token", HASwitch: "switch.printer"}
	offline := buildView(cfg, prusalink.Snapshot{Online: false, Err: "nede"}, "", false, false)
	if line(offline, idPowerOn).text != "Slå på printer" || line(offline, idPowerOn).disabled {
		t.Fatalf("%+v", line(offline, idPowerOn))
	}
	if !line(offline, idPowerOff).disabled {
		t.Fatal("power off should stay inactive while the printer is off")
	}
	online := buildView(cfg, prusalink.Snapshot{Online: true, State: "IDLE"}, "", false, false)
	if !line(online, idPowerOn).disabled || line(online, idPowerOff).disabled {
		t.Fatalf("idle power %+v %+v", line(online, idPowerOn), line(online, idPowerOff))
	}
	printing := buildView(cfg, prusalink.Snapshot{Online: true, State: "PRINTING", JobID: 1}, "", false, false)
	if !line(printing, idPowerOff).disabled {
		t.Fatal("power off should wait until the job is finished")
	}
}

func TestPushoverMenu(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85, PushoverUser: "user", PushoverToken: "token"}
	s := prusalink.Snapshot{Online: true, State: "IDLE"}
	v := buildView(cfg, s, "", false, false)
	if line(v, idTestPush).text != "Test Pushover" || line(v, idTestPush).disabled {
		t.Fatalf("%+v", line(v, idTestPush))
	}
	if topLine(v, idTestPush).text != "" {
		t.Fatal("pushover test should stay in the Oppsett submenu")
	}
	if len(line(v, idSetup).children) != 2 {
		t.Fatalf("setup %+v", line(v, idSetup))
	}
	busy := buildView(cfg, s, "", true, false)
	if !line(busy, idTestPush).disabled {
		t.Fatal("test push should wait while a command is running")
	}
}

func TestBuildViewHeatingAndPrinting(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85}
	heating := prusalink.Snapshot{
		Online: true, State: "FINISHED", HasTemps: true,
		TempNozzle: 160, TargetNozzle: 230, TempBed: 50, TargetBed: 85,
	}
	hv := buildView(cfg, heating, "", false, false)
	if hv.kind != kindHeating {
		t.Fatalf("heat kind %d", hv.kind)
	}
	if line(hv, idHeatOff).disabled || line(hv, idPreheat).disabled {
		t.Fatal("heat controls should be enabled while the printer is free and hot")
	}

	printing := prusalink.Snapshot{
		Online: true, State: "PRINTING", JobID: 9, JobName: "del.bgcode",
		HasTemps: true, TempNozzle: 230, TargetNozzle: 230, TempBed: 85, TargetBed: 85,
		HasProgress: true, Progress: 42, HasRemaining: true, TimeRemaining: 4000,
	}
	pv := buildView(cfg, printing, "", false, false)
	if pv.kind != kindPrinting || pv.progress != 42 {
		t.Fatalf("print view %+v", pv)
	}
	if !line(pv, idPreheat).disabled || !line(pv, idHeatOff).disabled {
		t.Fatal("heat controls should be disabled while printing")
	}
	if line(pv, idPause).disabled || line(pv, idPause).text != "Pause" {
		t.Fatalf("pause %+v", line(pv, idPause))
	}
	if line(pv, idCancel).disabled {
		t.Fatal("cancel should be enabled")
	}
	if line(pv, idJob).text != "del.bgcode" {
		t.Fatal(line(pv, idJob).text)
	}
	if !strings.Contains(line(pv, idProgress).text, "42 %") || !strings.Contains(line(pv, idProgress).text, "1 t 6 min") {
		t.Fatal(line(pv, idProgress).text)
	}
	if len([]rune(pv.tooltip)) > 127 {
		t.Fatalf("tooltip len %d", len([]rune(pv.tooltip)))
	}
}

func TestPausedAndBusyAndTooltipCap(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85}
	paused := prusalink.Snapshot{Online: true, State: "PAUSED", JobID: 3, HasProgress: true, Progress: 10}
	pv := buildView(cfg, paused, "", false, false)
	if line(pv, idPause).text != "Fortsett" || line(pv, idPause).disabled {
		t.Fatalf("resume %+v", line(pv, idPause))
	}

	busy := buildView(cfg, paused, "", true, false)
	if !line(busy, idPause).disabled || !line(busy, idCancel).disabled {
		t.Fatal("actions should be disabled while a command is running")
	}

	long := prusalink.Snapshot{
		Online:   false,
		Err:      strings.Repeat("feil ", 80),
		HasTemps: true, TempNozzle: 200, TargetNozzle: 230, TempBed: 80, TargetBed: 85,
	}
	tv := buildView(cfg, long, strings.Repeat("oppdatering ", 40), false, false)
	if n := len([]rune(tv.tooltip)); n > 127 {
		t.Fatalf("tooltip len %d: %s", n, tv.tooltip)
	}
	if line(tv, idState).text == "" || !strings.HasPrefix(line(tv, idState).text, "Ingen kontakt") {
		t.Fatal(line(tv, idState).text)
	}
}

func TestHotAndCooling(t *testing.T) {
	hot := prusalink.Snapshot{Online: true, State: "IDLE", HasTemps: true, TempNozzle: 229, TargetNozzle: 230, TempBed: 84, TargetBed: 85}
	label, kind, _ := describe(hot)
	if label != "Varm" || kind != kindHot {
		t.Fatalf("%s %d", label, kind)
	}
	cooling := prusalink.Snapshot{Online: true, State: "IDLE", HasTemps: true, TempNozzle: 80, TargetNozzle: 0, TempBed: 40, TargetBed: 0}
	label, kind, _ = describe(cooling)
	if label != "Avkjøling" || kind != kindCooling {
		t.Fatalf("%s %d", label, kind)
	}
}

func line(v view, id int) menuLine {
	return findLine(v.lines, id)
}

func topLine(v view, id int) menuLine {
	for _, l := range v.lines {
		if l.id == id {
			return l
		}
	}
	return menuLine{}
}

func findLine(lines []menuLine, id int) menuLine {
	for _, l := range lines {
		if l.id == id {
			return l
		}
		if got := findLine(l.children, id); got.id != 0 {
			return got
		}
	}
	return menuLine{}
}
