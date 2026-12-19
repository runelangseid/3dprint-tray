package prusalink

import "testing"

func TestCleanStatusMessage(t *testing.T) {
	if cleanStatusMessage(" OK ") != "" || cleanStatusMessage("ok") != "" || cleanStatusMessage("") != "" {
		t.Fatal("OK should be ignored")
	}
	if cleanStatusMessage("Filament runout") != "Filament runout" {
		t.Fatal(cleanStatusMessage("Filament runout"))
	}
}

func TestIsOwnJob(t *testing.T) {
	if !IsOwnJob(PreheatFilename) || !IsOwnJob(`usb\`+HeatOffFilename) {
		t.Fatal("utility jobs should be recognized")
	}
	if IsOwnJob("del.bgcode") || IsOwnJob("") {
		t.Fatal("real jobs should not match")
	}
}
