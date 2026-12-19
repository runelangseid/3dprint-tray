package prusalink

import (
	"strings"
	"testing"

	"3dprint-tray/internal/config"
)

func TestHeatGcode(t *testing.T) {
	cfg := config.Config{Title: "MK4S", Nozzle: 230, Bed: 85, TimerMinutes: 30, Model: "MK4S", NozzleDiameter: "0.4"}
	pre := preheatGcode(cfg)
	if !strings.Contains(pre, "M104 S230") || !strings.Contains(pre, "M140 S85") || !strings.Contains(pre, "M86 S1800") {
		t.Fatal(pre)
	}
	if !strings.Contains(pre, `M862.3 P "MK4S"`) || !strings.Contains(pre, "M862.1 P0.4") {
		t.Fatal(pre)
	}
	off := heatOffGcode(cfg)
	if !strings.Contains(off, "M104 S0") || !strings.Contains(off, "M140 S0") || strings.Contains(off, "M86 S") {
		t.Fatal(off)
	}
}

func TestCanPreheat(t *testing.T) {
	if !CanPreheat("idle") || !CanPreheat("FINISHED") {
		t.Fatal("idle and finished should allow preheat")
	}
	if CanPreheat("PRINTING") || CanPreheat("BUSY") {
		t.Fatal("printing should not allow preheat")
	}
}
