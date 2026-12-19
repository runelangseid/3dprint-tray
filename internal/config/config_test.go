package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadPushover(t *testing.T) {
	off, err := Load(writeSettings(t, baseSettings+""))
	if err != nil {
		t.Fatal(err)
	}
	if off.PushoverEnabled() {
		t.Fatal("empty keys should disable pushover")
	}

	on, err := Load(writeSettings(t, baseSettings+"pushover_user = user-key\npushover_token = app-token\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !on.PushoverEnabled() || on.PushoverUser != "user-key" || on.PushoverToken != "app-token" {
		t.Fatalf("%+v", on)
	}

	_, err = Load(writeSettings(t, baseSettings+"pushover_user = user-key\n"))
	if err == nil || !strings.Contains(err.Error(), "pushover_user") {
		t.Fatal(err)
	}
}

func TestLoadHomeAssistant(t *testing.T) {
	off, err := Load(writeSettings(t, baseSettings))
	if err != nil {
		t.Fatal(err)
	}
	if off.HAEnabled() {
		t.Fatal("empty Home Assistant settings should disable power on")
	}

	on, err := Load(writeSettings(t, baseSettings+"ha_url = 192.168.1.10:8123\nha_token = ha-token\nha_switch = Switch.Printer\n"))
	if err != nil {
		t.Fatal(err)
	}
	if !on.HAEnabled() || on.HAURL != "http://192.168.1.10:8123" || on.HASwitch != "switch.printer" {
		t.Fatalf("%+v", on)
	}

	_, err = Load(writeSettings(t, baseSettings+"ha_url = http://192.168.1.10:8123\n"))
	if err == nil || !strings.Contains(err.Error(), "ha_switch") {
		t.Fatal(err)
	}
}

func TestFindSettingsLocations(t *testing.T) {
	root := t.TempDir()
	exeDir := filepath.Join(root, "exe")
	userDir := filepath.Join(root, "user")
	cwd := filepath.Join(root, "cwd")
	for _, dir := range []string{exeDir, userDir, cwd} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	exeFile := filepath.Join(exeDir, settingsName)
	userFile := filepath.Join(userDir, settingsName)
	if err := os.WriteFile(exeFile, []byte("exe"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(userFile, []byte("user"), 0600); err != nil {
		t.Fatal(err)
	}
	got, err := findIn(exeDir, userDir, "", cwd)
	if err != nil || !samePath(got, exeFile) {
		t.Fatalf("got %s err %v", got, err)
	}

	if err := os.Remove(exeFile); err != nil {
		t.Fatal(err)
	}
	got, err = findIn(exeDir, userDir, "", cwd)
	if err != nil || !samePath(got, userFile) {
		t.Fatalf("user fallback %s err %v", got, err)
	}

	legacyDir := filepath.Join(root, "legacy")
	if err := os.Mkdir(legacyDir, 0700); err != nil {
		t.Fatal(err)
	}
	legacyFile := filepath.Join(legacyDir, settingsName)
	if err := os.WriteFile(legacyFile, []byte("legacy"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(userFile); err != nil {
		t.Fatal(err)
	}
	got, err = findIn(exeDir, userDir, legacyDir, cwd)
	if err != nil || !samePath(got, legacyFile) {
		t.Fatalf("legacy fallback %s err %v", got, err)
	}

	blocked := filepath.Join(root, "blocked")
	if err := os.WriteFile(blocked, []byte("x"), 0600); err != nil {
		t.Fatal(err)
	}
	freshUser := filepath.Join(root, "fresh-user")
	_, err = findIn(filepath.Join(blocked, "bin"), freshUser, "", "")
	if err == nil || !strings.Contains(err.Error(), filepath.Join(freshUser, settingsName)) {
		t.Fatal(err)
	}
	if _, statErr := os.Stat(filepath.Join(freshUser, settingsName)); statErr != nil {
		t.Fatal(statErr)
	}
}

func writeSettings(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "settings.ini")
	if err := os.WriteFile(path, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

const baseSettings = `username = maker
password = secret
ip = 192.168.1.34
title = MK4S
nozzle = 170
bed = 85
timer_minutes = 30
`
