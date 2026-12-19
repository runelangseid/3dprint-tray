package pushover

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestSend(t *testing.T) {
	var got http.Request
	var body string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = *r
		raw, _ := io.ReadAll(r.Body)
		body = string(raw)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"status":1,"request":"abc"}`)
	}))
	defer srv.Close()
	old := endpoint
	endpoint = srv.URL
	defer func() { endpoint = old }()

	err := Send(context.Background(), srv.Client(), "user-key", "app-token", Message{
		Title:    "MK4S",
		Message:  "Print ferdig: del.bgcode",
		URL:      "http://192.168.1.34/",
		URLTitle: "PrusaLink",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Method != http.MethodPost {
		t.Fatalf("method %s", got.Method)
	}
	if ct := got.Header.Get("Content-Type"); !strings.Contains(ct, "application/x-www-form-urlencoded") {
		t.Fatalf("content-type %s", ct)
	}
	form, err := url.ParseQuery(body)
	if err != nil {
		t.Fatal(err)
	}
	if form.Get("token") != "app-token" || form.Get("user") != "user-key" {
		t.Fatalf("%v", form)
	}
	if form.Get("message") != "Print ferdig: del.bgcode" || form.Get("title") != "MK4S" {
		t.Fatalf("%v", form)
	}
	if form.Get("url") != "http://192.168.1.34/" || form.Get("url_title") != "PrusaLink" {
		t.Fatalf("%v", form)
	}
	if form.Get("priority") != "" {
		t.Fatalf("priority %q", form.Get("priority"))
	}
}

func TestSendPriorityAndRejection(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		form, _ := url.ParseQuery(string(raw))
		w.Header().Set("Content-Type", "application/json")
		if form.Get("priority") != "1" {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = io.WriteString(w, `{"status":0,"errors":["user key is invalid"]}`)
			return
		}
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"status":0,"errors":["rate limit"]}`)
	}))
	defer srv.Close()
	old := endpoint
	endpoint = srv.URL
	defer func() { endpoint = old }()

	err := Send(context.Background(), srv.Client(), "user", "token", Message{Message: "Hei", Priority: PriorityHigh})
	if err == nil || Rejected(err) {
		t.Fatalf("rate limit should be retried, got %v", err)
	}
	err = Send(context.Background(), srv.Client(), "user", "token", Message{Message: "Hei"})
	if err == nil || !Rejected(err) || !strings.Contains(err.Error(), "user key is invalid") {
		t.Fatalf("got %v", err)
	}
}
