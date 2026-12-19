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
	prev, hadRun, err := readRun(valueName)
	if err != nil {
		t.Fatal(err)
	}
	legacyPrev, hadLegacyRun, err := readRun(legacyValueName)
	if err != nil {
		t.Fatal(err)
	}
	shortcut := shortcutPath(shortcutName)
	legacyShortcut := shortcutPath(legacyShortcutName)
	shortcutData := readIfExists(t, shortcut)
	legacyShortcutData := readIfExists(t, legacyShortcut)
	t.Cleanup(func() {
		restoreRun(t, valueName, prev, hadRun)
		restoreRun(t, legacyValueName, legacyPrev, hadLegacyRun)
		restoreFile(t, shortcut, shortcutData)
		restoreFile(t, legacyShortcut, legacyShortcutData)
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
	value, ok, err := readRun(valueName)
	if err != nil {
		t.Fatal(err)
	}
	if !ok || value == "" {
		t.Fatal("expected Run value")
	}
	if shortcutExists(shortcutName) || shortcutExists(legacyShortcutName) {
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

func readIfExists(t *testing.T, path string) []byte {
	t.Helper()
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		t.Fatal(err)
	}
	return data
}

func restoreRun(t *testing.T, name, prev string, had bool) {
	t.Helper()
	if had {
		if err := writeRun(name, prev); err != nil {
			t.Errorf("restore Run %s: %v", name, err)
		}
		return
	}
	if err := deleteRun(name); err != nil {
		t.Errorf("clear Run %s: %v", name, err)
	}
}

func restoreFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if path == "" {
		return
	}
	if data != nil {
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Errorf("restore %s: %v", path, err)
		}
		return
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Errorf("clear %s: %v", path, err)
	}
}
