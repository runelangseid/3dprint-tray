package tray

import (
	"fmt"
	"math"
	"strings"

	"3dprint-tray/internal/config"
	"3dprint-tray/internal/prusalink"
)

const (
	idNotice   = 1
	idTitle    = 2
	idState    = 3
	idNozzle   = 4
	idBed      = 5
	idJob      = 6
	idProgress = 7
	idPreheat  = 10
	idHeatOff  = 11
	idPause    = 12
	idCancel   = 13
	idOpen     = 14
	idRefresh  = 15
	idQuit     = 16
	idTestPush = 17
	idPowerOn   = 18
	idPowerOff  = 19
	idAutostart = 20
	idSetup     = 21
)

type iconKind int

const (
	kindOffline iconKind = iota
	kindIdle
	kindHeating
	kindHot
	kindCooling
	kindPrinting
	kindPaused
	kindError
	kindAttention
	kindBusy
)

type menuLine struct {
	text      string
	id        int
	disabled  bool
	checked   bool
	separator bool
	children  []menuLine
}

type view struct {
	tooltip  string
	kind     iconKind
	progress int
	lines    []menuLine
}

func buildView(cfg config.Config, s prusalink.Snapshot, notice string, busy bool, autostart bool) view {
	label, kind, progress := describe(s)
	v := view{
		tooltip:  tooltip(cfg.Title, s, label, notice),
		kind:     kind,
		progress: progress,
	}
	if strings.TrimSpace(notice) != "" {
		v.lines = append(v.lines, item(idNotice, truncate(oneLine(notice), 100), false))
		v.lines = append(v.lines, separator())
	}
	title := cfg.Title
	if title == "" {
		title = "Printer"
	}
	v.lines = append(v.lines,
		item(idTitle, title, false),
		item(idState, stateLine(label, s), false),
		item(idNozzle, "Dyse "+tempText(s.TempNozzle, s.TargetNozzle, s.HasTemps), false),
		item(idBed, "Seng "+tempText(s.TempBed, s.TargetBed, s.HasTemps), false),
	)
	if s.Online && s.JobName != "" && (kind == kindPrinting || kind == kindPaused) {
		v.lines = append(v.lines, item(idJob, truncate(s.JobName, 60), false))
	}
	if s.Online && (kind == kindPrinting || kind == kindPaused) {
		v.lines = append(v.lines, item(idProgress, progressText(s, progress), false))
	}

	preheatOn, heatOffOn, pauseOn, cancelOn := actionEnabled(s, busy)
	pauseLabel := "Pause"
	if strings.EqualFold(s.State, "PAUSED") {
		pauseLabel = "Fortsett"
	}
	v.lines = append(v.lines, separator())
	if cfg.HAEnabled() {
		v.lines = append(v.lines,
			item(idPowerOn, "Slå på printer", s.Online || busy),
			item(idPowerOff, "Slå av printer", powerOffDisabled(s, busy)),
		)
	}
	v.lines = append(v.lines,
		item(idPreheat, fmt.Sprintf("Forvarm PETG (%d / %d °C)", cfg.Nozzle, cfg.Bed), !preheatOn),
		item(idHeatOff, "Slå av varme", !heatOffOn),
		separator(),
		item(idPause, pauseLabel, !pauseOn),
		item(idCancel, "Avbryt jobb", !cancelOn),
		separator(),
		item(idOpen, "Åpne PrusaLink", false),
		item(idRefresh, "Oppdater nå", false),
	)
	setup := menuLine{id: idSetup, text: "Oppsett"}
	start := item(idAutostart, "Start med Windows", false)
	start.checked = autostart
	setup.children = append(setup.children, start)
	if cfg.PushoverEnabled() {
		setup.children = append(setup.children, item(idTestPush, "Test Pushover", busy))
	}
	v.lines = append(v.lines,
		separator(),
		setup,
		separator(),
		item(idQuit, "Avslutt", false),
	)
	return v
}

func powerOffDisabled(s prusalink.Snapshot, busy bool) bool {
	if busy || !s.Online {
		return true
	}
	switch strings.ToUpper(strings.TrimSpace(s.State)) {
	case "PRINTING", "PAUSED", "ATTENTION", "BUSY":
		return true
	default:
		return false
	}
}

func item(id int, text string, disabled bool) menuLine {
	return menuLine{id: id, text: text, disabled: disabled}
}

func separator() menuLine {
	return menuLine{separator: true}
}

func describe(s prusalink.Snapshot) (label string, kind iconKind, progress int) {
	progress = -1
	if !s.Online {
		if strings.TrimSpace(s.Err) == "" {
			return "Kobler til …", kindOffline, -1
		}
		return "Ingen kontakt", kindOffline, -1
	}
	switch strings.ToUpper(strings.TrimSpace(s.State)) {
	case "PRINTING":
		return "Printer", kindPrinting, progressOf(s)
	case "PAUSED":
		return "Pause", kindPaused, progressOf(s)
	case "ERROR":
		return "Feil", kindError, -1
	case "ATTENTION":
		return "Trenger tilsyn", kindAttention, -1
	case "BUSY":
		return "Opptatt", kindBusy, -1
	}
	switch heatPhase(s) {
	case "heating":
		return "Varmer", kindHeating, -1
	case "hot":
		return "Varm", kindHot, -1
	case "cooling":
		return "Avkjøling", kindCooling, -1
	}
	switch strings.ToUpper(strings.TrimSpace(s.State)) {
	case "FINISHED":
		return "Ferdig", kindIdle, -1
	case "STOPPED":
		return "Stoppet", kindIdle, -1
	default:
		return "Klar", kindIdle, -1
	}
}

func progressOf(s prusalink.Snapshot) int {
	if !s.HasProgress {
		return 0
	}
	p := int(math.Round(s.Progress))
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

func heatPhase(s prusalink.Snapshot) string {
	if !s.HasTemps {
		return "off"
	}
	nozzleOn := s.TargetNozzle >= 40
	bedOn := s.TargetBed >= 30
	if nozzleOn || bedOn {
		nozzleReady := !nozzleOn || s.TempNozzle+3 >= s.TargetNozzle
		bedReady := !bedOn || s.TempBed+2 >= s.TargetBed
		if nozzleReady && bedReady {
			return "hot"
		}
		return "heating"
	}
	if s.TempNozzle >= 45 || s.TempBed >= 35 {
		return "cooling"
	}
	return "off"
}

func actionEnabled(s prusalink.Snapshot, busy bool) (preheatOn, heatOffOn, pauseOn, cancelOn bool) {
	if busy || !s.Online {
		return
	}
	if prusalink.CanPreheat(s.State) {
		preheatOn = true
		switch heatPhase(s) {
		case "heating", "hot", "cooling":
			heatOffOn = true
		}
	}
	st := strings.ToUpper(strings.TrimSpace(s.State))
	if s.JobID > 0 && (st == "PRINTING" || st == "PAUSED") {
		pauseOn = true
	}
	if s.JobID > 0 && (st == "PRINTING" || st == "PAUSED" || st == "ATTENTION" || st == "BUSY") {
		cancelOn = true
	}
	return
}

func stateLine(label string, s prusalink.Snapshot) string {
	if !s.Online {
		if strings.TrimSpace(s.Err) == "" {
			return label
		}
		return truncate(label+": "+oneLine(s.Err), 90)
	}
	msg := strings.TrimSpace(s.PrinterMessage)
	if msg == "" {
		return label
	}
	return truncate(label+": "+oneLine(msg), 90)
}

func tempText(cur, tgt float64, has bool) string {
	if !has {
		return "—"
	}
	return fmt.Sprintf("%d / %d °C", roundDeg(cur), roundDeg(tgt))
}

func progressText(s prusalink.Snapshot, progress int) string {
	text := fmt.Sprintf("%d %%", progress)
	if s.HasRemaining && s.TimeRemaining > 0 {
		text += " · " + fmtRemaining(s.TimeRemaining) + " igjen"
	}
	return text
}

func tooltip(title string, s prusalink.Snapshot, label, notice string) string {
	if title == "" {
		title = "Printer"
	}
	parts := []string{title + " · " + label}
	if s.HasTemps {
		parts = append(parts,
			fmt.Sprintf("dyse %d/%d °C", roundDeg(s.TempNozzle), roundDeg(s.TargetNozzle)),
			fmt.Sprintf("seng %d/%d °C", roundDeg(s.TempBed), roundDeg(s.TargetBed)),
		)
	}
	if s.Online && s.JobName != "" {
		parts = append(parts, s.JobName)
	}
	printing := strings.EqualFold(s.State, "PRINTING") || strings.EqualFold(s.State, "PAUSED")
	if s.Online && printing && s.HasProgress {
		parts = append(parts, fmt.Sprintf("%d%%", roundDeg(s.Progress)))
	}
	if s.Online && printing && s.HasRemaining && s.TimeRemaining > 0 {
		parts = append(parts, fmtRemaining(s.TimeRemaining)+" igjen")
	}
	if !s.Online && strings.TrimSpace(s.Err) != "" {
		parts = append(parts, oneLine(s.Err))
	}
	tip := strings.Join(parts, " · ")
	if strings.TrimSpace(notice) != "" {
		tip = oneLine(notice) + " · " + tip
	}
	return truncate(tip, 127)
}

func fmtRemaining(sec int) string {
	if sec < 60 {
		return "under 1 min"
	}
	min := sec / 60
	if min < 60 {
		return fmt.Sprintf("%d min", min)
	}
	return fmt.Sprintf("%d t %d min", min/60, min%60)
}

func roundDeg(v float64) int {
	return int(math.Round(v))
}

func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	if n < 1 {
		return ""
	}
	return string(r[:n-1]) + "…"
}

func iconBucket(progress int) int {
	if progress < 0 {
		return -1
	}
	if progress > 100 {
		progress = 100
	}
	return (progress / 5) * 5
}
