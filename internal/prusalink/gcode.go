package prusalink

import (
	"fmt"
	"strings"

	"3dprint-tray/internal/config"
)

const (
	PreheatFilename = "petg-preheat.gcode"
	HeatOffFilename = "heat-off.gcode"
)

func IsOwnJob(name string) bool {
	name = strings.ReplaceAll(name, "\\", "/")
	if i := strings.LastIndex(name, "/"); i >= 0 {
		name = name[i+1:]
	}
	switch strings.ToLower(strings.TrimSpace(name)) {
	case PreheatFilename, HeatOffFilename:
		return true
	default:
		return false
	}
}

func CanPreheat(state string) bool {
	switch strings.ToUpper(strings.TrimSpace(state)) {
	case "IDLE", "READY", "FINISHED", "STOPPED":
		return true
	default:
		return false
	}
}

func printerChecks(cfg config.Config) string {
	var b strings.Builder
	if cfg.NozzleDiameter != "" {
		fmt.Fprintf(&b, "M862.1 P%s ; nozzle diameter check\n", cfg.NozzleDiameter)
	}
	if cfg.Model != "" {
		fmt.Fprintf(&b, "M862.3 P \"%s\" ; printer model check\n", cfg.Model)
	}
	b.WriteString("M862.5 P2 ; g-code level check\n")
	b.WriteString("M862.6 P\"Input shaper\" ; FW feature check\n")
	return b.String()
}

func preheatGcode(cfg config.Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "; %s PETG preheat\n", cfg.Title)
	b.WriteString(printerChecks(cfg))
	fmt.Fprintf(&b, "M140 S%d ; heat bed\n", cfg.Bed)
	fmt.Fprintf(&b, "M104 S%d ; heat nozzle\n", cfg.Nozzle)
	if cfg.TimerMinutes > 0 {
		fmt.Fprintf(&b, "M86 S%d ; safety timer, seconds\n", cfg.TimerMinutes*60)
	}
	return b.String()
}

func heatOffGcode(cfg config.Config) string {
	var b strings.Builder
	fmt.Fprintf(&b, "; %s heat off\n", cfg.Title)
	b.WriteString(printerChecks(cfg))
	b.WriteString("M104 S0 ; nozzle off\n")
	b.WriteString("M140 S0 ; bed off\n")
	return b.String()
}
