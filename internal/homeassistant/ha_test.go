package homeassistant

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTurnOn(t *testing.T) {
	var gotAuth, gotPath, gotEntity string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		gotPath = r.URL.Path
		raw, _ := io.ReadAll(r.Body)
		var body map[string]string
		_ = json.Unmarshal(raw, &body)
		gotEntity = body["entity_id"]
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("[]"))
	}))
	defer srv.Close()

	if err := TurnOn(context.Background(), srv.Client(), srv.URL, "secret-token", "switch.printer"); err != nil {
		t.Fatal(err)
	}
	if gotAuth != "Bearer secret-token" || gotPath != "/api/services/homeassistant/turn_on" || gotEntity != "switch.printer" {
		t.Fatalf("auth %q path %q entity %q", gotAuth, gotPath, gotEntity)
	}

	if err := TurnOff(context.Background(), srv.Client(), srv.URL, "secret-token", "switch.printer"); err != nil {
		t.Fatal(err)
	}
	if gotPath != "/api/services/homeassistant/turn_off" || gotEntity != "switch.printer" {
		t.Fatalf("path %q entity %q", gotPath, gotEntity)
	}
}

func TestTurnOnRejectsBadToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	err := TurnOn(context.Background(), srv.Client(), srv.URL, "bad", "switch.printer")
	if err == nil || !strings.Contains(err.Error(), "nøkkelen") {
		t.Fatalf("got %v", err)
	}
}
