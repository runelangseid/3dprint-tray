// +build windows

package autostart

import (
	"os"
	"testing"
)

func TestCommandForQuotesPath(t *testing.T) {
	got := commandFor(`C:\Program Files\3dprint-tray\3dprint-tray.exe`)
	want := `"C:\Program Files\3dprint-tray\3dprint-tray.exe"`
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	if commandFor(`"C:\3dprint-tray.exe"`) != `"C:\3dprint-tray.exe"` {
		t.Fatal(commandFor(`"C:\3dprint-tray.exe"`))
	}
}

func TestSetAndEnabled(t *testing.T) {
	prev, hadRun, err := readRun()
	if err != nil {
		t.Fatal(err)
	}
	shortcut := shortcutPath()
	var shortcutData []byte
	if shortcutExists() {
		shortcutData, err = os.ReadFile(shortcut)
		if err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() {
		if hadRun {
			if err := writeRun(prev); err != nil {
				t.Errorf("restore Run: %v", err)
			}
		} else if err := deleteRun(); err != nil {
			t.Errorf("clear Run: %v", err)
		}
		if shortcutData != nil {
			if err := os.WriteFile(shortcut, shortcutData, 0644); err != nil {
				t.Errorf("restore shortcut: %v", err)
			}
			return
		}
		if err := removeShortcut(); err != nil {
			t.Errorf("clear shortcut: %v", err)
		}
	})

	if err := Set(true); err != nil {
		t.Fatal(err)
	}
	on, err := Enabled()
	if err != nil {
		t.Fatal(err)
	}
	if !on {
		t.Fatal("expected autostart to be on")
	}
	value, ok, err := readRun()
	if err != nil {
		t.Fatal(err)
	}
	if !ok || value == "" {
		t.Fatal("expected Run value")
	}
	if shortcutExists() {
		t.Fatal("startup shortcut should be removed when Run is used")
	}

	if err := Set(false); err != nil {
		t.Fatal(err)
	}
	on, err = Enabled()
	if err != nil {
		t.Fatal(err)
	}
	if on {
		t.Fatal("expected autostart to be off")
	}
}
