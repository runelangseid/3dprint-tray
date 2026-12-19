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
