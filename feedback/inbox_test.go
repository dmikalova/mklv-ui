package feedback

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestInboxSend checks the post: the token, the audience, and the page and
// the follow-up in their own values.
func TestInboxSend(t *testing.T) {
	var (
		got  inboxPost
		auth string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("bad body: %v", err)
		}

		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	var aud string

	in := &Inbox{
		URL: srv.URL + "/hooks/feedback",
		Token: func(_ context.Context, a string) (string, error) {
			aud = a

			return "tok", nil
		},
	}

	err := in.Send(context.Background(), Message{
		Title: "gallery.keyforge.cards feedback",
		Body:  "The search is slow.",
		Site:  "gallery.keyforge.cards",
		Page:  "https://gallery.keyforge.cards/",
		Fields: []Field{
			{Name: FieldPage, Value: "https://gallery.keyforge.cards/"},
			{Name: FieldFollowUp, Value: "Email · account a1 (Ada)"},
			{Name: "Day", Value: "2026-12-10"},
		},
		FollowUp: FollowUpEmail,
		Person:   &Person{ID: "a1", Name: "Ada"},
	})
	if err != nil {
		t.Fatal(err)
	}

	if auth != "Bearer tok" || aud != srv.URL {
		t.Fatalf("authorization %q, audience %q", auth, aud)
	}

	if got.Site != "gallery.keyforge.cards" || got.Page != "https://gallery.keyforge.cards/" ||
		got.Account != "a1" || got.FollowUp != FollowUpEmail || len(got.Fields) != 1 ||
		got.Fields[0].Name != "Day" || got.Body != "The search is slow." {
		t.Fatalf("post %+v", got)
	}
}

// TestInboxErrors checks that a refused post, a failed token and a missing
// URL are errors.
func TestInboxErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	tok := func(context.Context, string) (string, error) { return "tok", nil }

	if err := (&Inbox{URL: srv.URL, Token: tok}).Send(
		context.Background(),
		Message{Title: "t"},
	); err == nil ||
		!strings.Contains(err.Error(), "403") {
		t.Fatalf("refused post: %v", err)
	}

	noTok := func(context.Context, string) (string, error) { return "", errors.New("no metadata") }
	if err := (&Inbox{URL: srv.URL, Token: noTok}).Send(
		context.Background(),
		Message{},
	); err == nil {
		t.Fatal("a failed token sent the post")
	}

	var nilInbox *Inbox
	if nilInbox.Enabled() || NewInbox(" ").Enabled() {
		t.Fatal("an inbox without a URL is enabled")
	}

	if err := nilInbox.Send(context.Background(), Message{}); err == nil {
		t.Fatal("a nil inbox sent")
	}
}

// TestMetadataToken checks the request to the metadata server.
func TestMetadataToken(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Metadata-Flavor") != "Google" ||
			r.URL.Query().Get("audience") != "https://admin.keyforge.cards" ||
			r.URL.Query().Get("format") != "full" {
			w.WriteHeader(http.StatusBadRequest)

			return
		}

		_, _ = io.WriteString(w, "id-token\n")
	}))
	defer srv.Close()

	// The client sends each request to the test server.
	c := &http.Client{Transport: rewrite{to: srv.URL}}

	got, err := metadataToken(context.Background(), c, "https://admin.keyforge.cards")
	if err != nil || got != "id-token" {
		t.Fatalf("token %q, %v", got, err)
	}

	if _, err := metadataToken(context.Background(), c, "https://other"); err == nil {
		t.Fatal("a bad answer gave a token")
	}
}

// rewrite sends each request to the host of to.
type rewrite struct{ to string }

func (rw rewrite) RoundTrip(r *http.Request) (*http.Response, error) {
	u := *r.URL
	u.Scheme, u.Host = "http", strings.TrimPrefix(rw.to, "http://")
	r2 := r.Clone(r.Context())
	r2.URL = &u

	return http.DefaultTransport.RoundTrip(r2)
}

type stub struct {
	on   bool
	err  error
	sent int
}

func (s *stub) Enabled() bool { return s.on }

func (s *stub) Send(context.Context, Message) error {
	s.sent++

	return s.err
}

// TestAlert checks that a failed send returns the error and posts a notice
// to the alarm, without the text of the message.
func TestAlert(t *testing.T) {
	ctx := context.Background()

	inbox, alarm := &stub{on: true}, &capture{on: true}
	a := &Alert{Sender: inbox, Alarm: alarm}

	m := Message{Site: "gallery.keyforge.cards", Title: "Feedback", Body: "secret text",
		Fields: []Field{{Name: "Day", Value: "3"}}}

	if err := a.Send(ctx, m); err != nil || inbox.sent != 1 || len(alarm.got) != 0 {
		t.Fatalf("good send: %v %d %d", err, inbox.sent, len(alarm.got))
	}

	inbox.err = errors.New("down")
	if err := a.Send(ctx, m); err == nil {
		t.Fatal("a failed send gave no error")
	}

	if len(alarm.got) != 1 {
		t.Fatalf("alarm got %d notices, want 1", len(alarm.got))
	}

	n := alarm.got[0]
	if n.Site != m.Site || strings.Contains(n.Body, "secret text") || len(n.Fields) != 0 ||
		!strings.Contains(n.Body, "down") {
		t.Errorf("notice = %+v", n)
	}

	inbox.on = false
	if a.Enabled() {
		t.Fatal("enabled with the sender off")
	}

	if err := a.Send(ctx, m); err == nil {
		t.Fatal("no sender gave no error")
	}
}

// capture is a Sender that keeps each message.
type capture struct {
	on  bool
	got []Message
}

func (c *capture) Enabled() bool { return c.on }

func (c *capture) Send(_ context.Context, m Message) error {
	c.got = append(c.got, m)

	return nil
}

// TestNewSender checks the sender of each place.
func TestNewSender(t *testing.T) {
	t.Setenv("K_SERVICE", "")
	t.Setenv(InboxURLEnv, "")

	if s, ok := NewSender("https://discord.example/w").(*Discord); !ok || !s.Enabled() {
		t.Fatalf("local: %T", s)
	}

	if NewSender("").Enabled() {
		t.Fatal("local without a webhook is enabled")
	}

	t.Setenv("K_SERVICE", "keyforge-gallery")

	f, ok := NewSender("https://discord.example/w").(*Alert)
	if !ok || f.Sender.(*Inbox).URL != DefaultInboxURL || !f.Alarm.Enabled() {
		t.Fatalf("Cloud Run: %+v", f)
	}

	t.Setenv(InboxURLEnv, "http://localhost:8095/hooks/feedback")

	if f, ok := NewSender("").(*Alert); !ok ||
		f.Sender.(*Inbox).URL != "http://localhost:8095/hooks/feedback" {
		t.Fatalf("URL from the environment: %+v", f)
	}

	t.Setenv(InboxURLEnv, "off")

	if _, ok := NewSender("https://discord.example/w").(*Discord); !ok {
		t.Fatal("off did not turn the inbox off")
	}
}

// TestHandlerFillsTheInboxValues checks that the handler gives the sender
// the site, the page and the follow-up.
func TestHandlerFillsTheInboxValues(t *testing.T) {
	s := &stubCapture{}
	h := New(Config{
		Site:     "gallery.keyforge.cards",
		Sender:   s,
		Identify: func(*http.Request) (Person, bool) { return Person{ID: "a1", Name: "Ada"}, true },
	})

	r := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(
		`{"message":"hi","page":"https://gallery.keyforge.cards/x","contact":"discord"}`))
	h.ServeHTTP(httptest.NewRecorder(), r)

	m := s.m
	if m.Site != "gallery.keyforge.cards" || m.Page != "https://gallery.keyforge.cards/x" ||
		m.FollowUp != FollowUpDiscord || m.Person == nil || m.Person.ID != "a1" {
		t.Fatalf("message %+v", m)
	}
}

type stubCapture struct{ m Message }

func (s *stubCapture) Enabled() bool { return true }

func (s *stubCapture) Send(_ context.Context, m Message) error {
	s.m = m

	return nil
}
