package feedback

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func noWait(int) time.Duration { return 0 }

func TestSend(t *testing.T) {
	var got payload

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(body, &got); err != nil {
			t.Errorf("bad payload: %v", err)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	at := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	d := &Discord{URL: srv.URL, Backoff: noWait, Now: func() time.Time { return at }}

	err := d.Send(context.Background(), Message{
		Title:  "Suggestion",
		Body:   "@everyone play a deck",
		Fields: []Field{{Name: "Board", Value: ""}},
	})
	if err != nil {
		t.Fatal(err)
	}

	if len(got.Embeds) != 1 || got.Embeds[0].Description != "@everyone play a deck" {
		t.Fatalf("payload = %+v", got)
	}

	e := got.Embeds[0]
	if e.Fields[0].Value != "-" {
		t.Errorf("an empty field became %q, want -", e.Fields[0].Value)
	}

	if e.Color != DefaultColor || e.Timestamp != "2026-12-03T12:00:00Z" {
		t.Errorf("color %x, time stamp %s", e.Color, e.Timestamp)
	}

	if got.AllowedMentions.Parse == nil || len(got.AllowedMentions.Parse) != 0 {
		t.Errorf("allowed mentions = %+v, want an empty list", got.AllowedMentions)
	}

	d.Color = 0x123456
	if err := d.Send(
		context.Background(),
		Message{Title: "x"},
	); err != nil ||
		got.Embeds[0].Color != 0x123456 {
		t.Errorf("color = %x, %v", got.Embeds[0].Color, err)
	}
}

func TestSendRetries(t *testing.T) {
	var calls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			w.WriteHeader(http.StatusTooManyRequests)

			return
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	d := &Discord{URL: srv.URL, Backoff: noWait}
	if err := d.Send(context.Background(), Message{Title: "x"}); err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 3 {
		t.Errorf("%d calls, want 3", calls.Load())
	}
}

func TestSendGivesUp(t *testing.T) {
	var calls atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer srv.Close()

	d := &Discord{URL: srv.URL, Backoff: noWait}
	if err := d.Send(context.Background(), Message{Title: "x"}); err == nil {
		t.Fatal("Send accepted a 400")
	}

	if calls.Load() != 1 {
		t.Errorf("%d calls, want 1: a 400 is not retried", calls.Load())
	}

	calls.Store(0)

	srv5 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv5.Close()

	d.URL = srv5.URL
	if err := d.Send(
		context.Background(),
		Message{Title: "x"},
	); err == nil ||
		calls.Load() != attempts {
		t.Errorf("a 5xx: %d calls, %v", calls.Load(), err)
	}
}

func TestSendStopsWithTheContext(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()

	ctx, cancel := context.WithCancel(context.Background())
	d := &Discord{URL: srv.URL, Backoff: func(int) time.Duration {
		cancel()

		return time.Hour
	}}

	if err := d.Send(ctx, Message{Title: "x"}); err == nil {
		t.Fatal("Send did not stop")
	}
}

func TestSendHidesTheWebhook(t *testing.T) {
	d := &Discord{URL: "https://127.0.0.1:1/api/webhooks/1/secret-token", Backoff: noWait}

	err := d.Send(context.Background(), Message{Title: "x"})
	if err == nil {
		t.Fatal("Send reached a closed port")
	}

	if strings.Contains(err.Error(), "secret-token") {
		t.Errorf("error shows the webhook: %v", err)
	}

	d = &Discord{URL: "https://bad host/secret-token"}
	if err := d.Send(
		context.Background(),
		Message{},
	); err == nil ||
		strings.Contains(err.Error(), "secret-token") {
		t.Errorf("bad URL error = %v", err)
	}
}

func TestDisabled(t *testing.T) {
	var d *Discord
	if d.Enabled() {
		t.Error("a nil Discord is enabled")
	}

	if NewDiscord("  ").Enabled() {
		t.Error("a blank webhook is enabled")
	}

	if got := NewDiscord(" https://discord/x ").URL; got != "https://discord/x" {
		t.Errorf("URL = %q", got)
	}

	if err := (&Discord{}).Send(context.Background(), Message{}); err == nil {
		t.Error("an empty Discord sent")
	}
}

func TestTruncate(t *testing.T) {
	if got := truncate("ÆÆÆÆÆ", 4); got != "Æ..." {
		t.Errorf("truncate = %q", got)
	}

	if got := truncate("abc", 4); got != "abc" {
		t.Errorf("truncate = %q", got)
	}
}

func TestBackoff(t *testing.T) {
	if got := (&Discord{}).backoff(2); got != 2*time.Second {
		t.Errorf("backoff(2) = %s", got)
	}
}

func TestReadWebhook(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.json")

	if got, err := ReadWebhook(path); err != nil || got != "" {
		t.Errorf("missing file = %q, %v", got, err)
	}

	if got, err := ReadWebhook(filepath.Join(dir, "nope", "config.json")); err != nil || got != "" {
		t.Errorf("missing directory = %q, %v", got, err)
	}

	if err := os.WriteFile(
		path,
		[]byte(`{"DISCORD_WEBHOOK":" https://discord/x "}`),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	if got, err := ReadWebhook(path); err != nil || got != "https://discord/x" {
		t.Errorf("webhook = %q, %v", got, err)
	}

	if err := os.WriteFile(path, []byte(`{`), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ReadWebhook(path); err == nil {
		t.Error("bad JSON parsed")
	}

	if _, err := ReadWebhook(dir); err == nil {
		t.Error("a directory read as a file")
	}
}
