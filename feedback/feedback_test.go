package feedback_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/feedback"
)

// fakeSender keeps the sent messages. err fails each send.
type fakeSender struct {
	off  bool
	err  error
	sent []feedback.Message
}

func (f *fakeSender) Enabled() bool { return !f.off }

func (f *fakeSender) Send(_ context.Context, m feedback.Message) error {
	if f.err != nil {
		return f.err
	}

	f.sent = append(f.sent, m)

	return nil
}

// fakeStore keeps the messages.
type fakeStore struct {
	err, markErr error
	added        []feedback.Submission
	sent         []int64
}

func (f *fakeStore) Add(_ context.Context, s feedback.Submission) (int64, error) {
	if f.err != nil {
		return 0, f.err
	}

	f.added = append(f.added, s)

	return int64(len(f.added)), nil
}

func (f *fakeStore) MarkSent(_ context.Context, id int64) error {
	f.sent = append(f.sent, id)

	return f.markErr
}

func post(h http.Handler, body string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(http.MethodPost, "/api/feedback", strings.NewReader(body))
	r.RemoteAddr = "192.0.2.1:1234"

	for _, c := range cookies {
		r.AddCookie(c)
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

func field(m feedback.Message, name string) string {
	for _, f := range m.Fields {
		if f.Name == name {
			return f.Value
		}
	}

	return ""
}

func errorOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()

	var body map[string]string
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("body %q: %v", w.Body, err)
	}

	return body["error"]
}

// TestHandlerPosts checks the message of the keyfordle form: the title, the
// text, the page and the day.
func TestHandlerPosts(t *testing.T) {
	s := &fakeSender{}
	h := feedback.New(feedback.Config{
		Site:     "keyfordle.keyforge.cards",
		Sender:   s,
		Describe: feedback.Day("Day", "date", nil),
	})

	w := post(h, `{"message":" Hi @everyone\nline two ",`+
		`"page":"https://keyfordle.keyforge.cards/?date=2024-02-03","date":"2024-02-03"}`)
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}

	if len(s.sent) != 1 {
		t.Fatalf("%d messages sent", len(s.sent))
	}

	m := s.sent[0]
	if m.Title != "keyfordle.keyforge.cards feedback" || m.Body != "Hi @everyone\nline two" {
		t.Errorf("message = %+v", m)
	}

	if got := field(m, "Page"); got != "https://keyfordle.keyforge.cards/?date=2024-02-03" {
		t.Errorf("Page = %q", got)
	}

	if got := field(m, "Day"); got != "2024-02-03" {
		t.Errorf("Day = %q", got)
	}
}

// TestHandlerDropsForeignPagesAndBadDays checks that a page of another site
// is dropped, and that a bad day becomes the local day of the reader.
func TestHandlerDropsForeignPagesAndBadDays(t *testing.T) {
	s := &fakeSender{}
	now := func() time.Time { return time.Date(2026, 12, 1, 7, 0, 0, 0, time.UTC) }
	h := feedback.New(feedback.Config{
		Site:     "keyfordle.keyforge.cards",
		Sender:   s,
		Describe: feedback.Day("Day", "date", now),
	})

	body := `{"message":"hi","page":"https://evil.example/","date":"not a day"}`
	if w := post(h, body); w.Code != http.StatusNoContent {
		t.Fatalf("status = %d: %s", w.Code, w.Body)
	}

	if m := s.sent[0]; field(m, "Page") != "" || field(m, "Day") != "2026-12-01" {
		t.Errorf("fields = %+v", m.Fields)
	}

	// The tz cookie makes today the date of the reader.
	if w := post(
		h,
		body,
		&http.Cookie{Name: "tz", Value: "America/Los_Angeles"},
	); w.Code != http.StatusNoContent {
		t.Fatalf("status = %d", w.Code)
	}

	if got := field(s.sent[1], "Day"); got != "2026-11-30" {
		t.Errorf("Day with tz = %q", got)
	}

	// A local page URL is kept, a long one is cut.
	long := "http://localhost:8080/" + strings.Repeat("é", 300)
	if w := post(h, `{"message":"hi","page":"`+long+`"}`); w.Code != http.StatusNoContent {
		t.Fatalf("status = %d", w.Code)
	}

	if got := field(
		s.sent[2],
		"Page",
	); len(got) > 300 ||
		!strings.HasPrefix(got, "http://localhost:8080/é") {
		t.Errorf("Page = %q (%d bytes)", got, len(got))
	}
}

// TestHandlerChecksTheMessageAndTheRate checks the length of the message and
// the limit of the client IP.
func TestHandlerChecksTheMessageAndTheRate(t *testing.T) {
	now := time.Unix(0, 0)
	h := feedback.New(feedback.Config{
		Site:   "chains.keyforge.cards",
		Sender: &fakeSender{},
		Now:    func() time.Time { return now },
	})

	send := func(msg string) *httptest.ResponseRecorder {
		body, _ := json.Marshal(map[string]string{"message": msg})

		return post(h, string(body))
	}

	if w := send(
		"  ",
	); w.Code != http.StatusBadRequest ||
		errorOf(t, w) != "write 1 to 1500 characters" {
		t.Errorf("empty message = %d %s", w.Code, w.Body)
	}

	if w := send(strings.Repeat("a", h.MaxMessage()+1)); w.Code != http.StatusBadRequest {
		t.Errorf("long message = %d", w.Code)
	}

	if w := send(strings.Repeat("é", h.MaxMessage())); w.Code != http.StatusNoContent {
		t.Errorf("message at the limit = %d", w.Code)
	}

	for i := range feedback.DefaultBurst - 1 {
		if w := send("ok"); w.Code != http.StatusNoContent {
			t.Fatalf("message %d = %d", i, w.Code)
		}
	}

	if w := send(
		"one more",
	); w.Code != http.StatusTooManyRequests ||
		!strings.Contains(errorOf(t, w), "too much") {
		t.Errorf("over the limit = %d", w.Code)
	}

	now = now.Add(10 * time.Minute)

	for i := range feedback.DefaultBurst {
		if w := send("later"); w.Code != http.StatusNoContent {
			t.Errorf("message %d after 10 minutes = %d", i, w.Code)
		}
	}
}

func TestHandlerBadRequest(t *testing.T) {
	h := feedback.New(feedback.Config{Site: "x", Sender: &fakeSender{}})

	for _, body := range []string{"", "not json", `["a"]`} {
		if w := post(h, body); w.Code != http.StatusBadRequest || errorOf(t, w) != "bad request" {
			t.Errorf("body %q = %d %s", body, w.Code, w.Body)
		}
	}
}

func TestHandlerReportsSendFailure(t *testing.T) {
	h := feedback.New(feedback.Config{Site: "x", Sender: &fakeSender{err: errors.New("down")}})

	w := post(h, `{"message":"hi"}`)
	if w.Code != http.StatusBadGateway || errorOf(t, w) != "the feedback did not send" {
		t.Errorf("status = %d %s", w.Code, w.Body)
	}

	if got := w.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q", got)
	}
}

func TestHandlerOff(t *testing.T) {
	for name, cfg := range map[string]feedback.Config{
		"no sender":     {Site: "x"},
		"blank hook":    {Site: "x", Sender: feedback.NewDiscord("  ")},
		"sender is off": {Site: "x", Sender: &fakeSender{off: true}},
	} {
		h := feedback.New(cfg)

		w := post(h, `{"message":"hi"}`)
		if h.Enabled() || w.Code != http.StatusServiceUnavailable ||
			errorOf(t, w) != "feedback is off" {
			t.Errorf("%s: enabled %t, status %d", name, h.Enabled(), w.Code)
		}
	}

	var nilHandler *feedback.Handler
	if nilHandler.Enabled() {
		t.Error("a nil handler is enabled")
	}
}

// TestHandlerHoneypot checks that a bot gets a success and nothing is sent.
func TestHandlerHoneypot(t *testing.T) {
	s := &fakeSender{}
	h := feedback.New(feedback.Config{Site: "x", Sender: s})

	if w := post(
		h,
		`{"message":"buy now","website":"https://spam.example"}`,
	); w.Code != http.StatusNoContent {
		t.Errorf("status = %d", w.Code)
	}

	if len(s.sent) != 0 {
		t.Errorf("%d messages sent", len(s.sent))
	}
}

// bingo returns the configuration of the bingo suggestion flow: the
// "suggestion" field, a store, a board field and a Datastar-like answer.
func bingo(s feedback.Sender, st feedback.Store, got *feedback.Result) *feedback.Handler {
	return feedback.New(feedback.Config{
		Site:         "bingo.keyforge.cards",
		Title:        "Bingo suggestion",
		Sender:       s,
		Store:        st,
		MessageField: "suggestion",
		MaxMessage:   1000,
		Every:        12 * time.Minute,
		Describe: func(_ *http.Request, s feedback.Submission) []feedback.Field {
			link := ""
			if b := s.Values["board"]; b != "" {
				link = "https://bingo.keyforge.cards/b/" + b
			}

			return []feedback.Field{{Name: "Board", Value: link}}
		},
		Respond: func(w http.ResponseWriter, _ *http.Request, res feedback.Result) {
			*got = res

			w.WriteHeader(http.StatusOK)
		},
	})
}

// TestHandlerStores checks the flow of bingo: the store keeps the message,
// the title gets its ID, and a sent message is marked.
func TestHandlerStores(t *testing.T) {
	var res feedback.Result

	s, st := &fakeSender{}, &fakeStore{}
	h := bingo(s, st, &res)

	if w := post(
		h,
		`{"suggestion":"Add a vault spot","board":"abc123","website":""}`,
	); w.Code != http.StatusOK {
		t.Fatalf("status = %d", w.Code)
	}

	if res.Problem != feedback.ProblemNone || res.ID != 1 {
		t.Errorf("result = %+v", res)
	}

	if len(st.added) != 1 || st.added[0].Message != "Add a vault spot" ||
		st.added[0].Values["board"] != "abc123" {
		t.Fatalf("stored = %+v", st.added)
	}

	if _, ok := st.added[0].Values["suggestion"]; ok {
		t.Error("the message is in Values")
	}

	if len(s.sent) != 1 || s.sent[0].Title != "Bingo suggestion #1" ||
		field(s.sent[0], "Board") != "https://bingo.keyforge.cards/b/abc123" {
		t.Errorf("sent = %+v", s.sent)
	}

	if len(st.sent) != 1 || st.sent[0] != 1 {
		t.Errorf("marked = %v", st.sent)
	}

	post(h, `{"suggestion":"`+strings.Repeat("a", 1001)+`"}`)

	if res.Problem != feedback.ProblemTooLong || res.Message != "write 1 to 1000 characters" {
		t.Errorf("long = %+v", res)
	}

	if res.Problem.Status() != http.StatusBadRequest {
		t.Errorf("status of a long message = %d", res.Problem.Status())
	}
}

// TestHandlerStoresWhenTheSendFails checks that a stored message is a
// success, also if the send fails or Discord is off.
func TestHandlerStoresWhenTheSendFails(t *testing.T) {
	var res feedback.Result

	st := &fakeStore{}

	h := bingo(&fakeSender{err: errors.New("down")}, st, &res)
	post(h, `{"suggestion":"one"}`)

	if res.Problem != feedback.ProblemNone || len(st.added) != 1 || len(st.sent) != 0 {
		t.Errorf("failed send: result %+v, store %+v", res, st)
	}

	h = bingo(&fakeSender{off: true}, st, &res)
	if !h.Enabled() {
		t.Fatal("a handler with a store is not enabled")
	}

	post(h, `{"suggestion":"two"}`)

	if res.Problem != feedback.ProblemNone || len(st.added) != 2 || len(st.sent) != 0 {
		t.Errorf("Discord off: result %+v, store %+v", res, st)
	}

	st.markErr = errors.New("db down")
	h = bingo(&fakeSender{}, st, &res)
	post(h, `{"suggestion":"three"}`)

	if res.Problem != feedback.ProblemNone || len(st.sent) != 1 {
		t.Errorf("mark failure: result %+v, store %+v", res, st)
	}

	h = bingo(&fakeSender{}, &fakeStore{err: errors.New("db down")}, &res)
	post(h, `{"suggestion":"four"}`)

	if res.Problem != feedback.ProblemStore ||
		res.Problem.Status() != http.StatusInternalServerError {
		t.Errorf("store failure: result %+v", res)
	}
}

func TestProblemStatus(t *testing.T) {
	cases := map[feedback.Problem]int{
		feedback.ProblemNone:       http.StatusNoContent,
		feedback.ProblemOff:        http.StatusServiceUnavailable,
		feedback.ProblemBadRequest: http.StatusBadRequest,
		feedback.ProblemEmpty:      http.StatusBadRequest,
		feedback.ProblemTooLong:    http.StatusBadRequest,
		feedback.ProblemTooMany:    http.StatusTooManyRequests,
		feedback.ProblemStore:      http.StatusInternalServerError,
		feedback.ProblemSend:       http.StatusBadGateway,
	}

	for p, want := range cases {
		if got := p.Status(); got != want {
			t.Errorf("Problem %d: Status = %d, want %d", p, got, want)
		}
	}
}

func TestRespondJSON(t *testing.T) {
	w := httptest.NewRecorder()
	feedback.RespondJSON(
		w,
		nil,
		feedback.Result{Problem: feedback.ProblemTooMany, Message: "slow down"},
	)

	if w.Code != http.StatusTooManyRequests ||
		w.Header().Get("Content-Type") != "application/json" ||
		!bytes.Contains(w.Body.Bytes(), []byte(`"error":"slow down"`)) {
		t.Errorf("answer = %d %v %s", w.Code, w.Header(), w.Body)
	}
}

// TestHandlerFollowUp checks that only a reader that Identify knows gets a
// follow-up, and that the message names the account and no address.
func TestHandlerFollowUp(t *testing.T) {
	s := &fakeSender{}
	h := feedback.New(feedback.Config{
		Site:   "x",
		Sender: s,
		Identify: func(r *http.Request) (feedback.Person, bool) {
			if c, err := r.Cookie("session"); err == nil && c.Value == "ada" {
				return feedback.Person{ID: "user-1", Name: "Ada"}, true
			}

			return feedback.Person{}, false
		},
	})
	ada := &http.Cookie{Name: "session", Value: "ada"}

	for _, tc := range []struct {
		name, body string
		cookies    []*http.Cookie
		want       string
	}{
		{"email", `{"message":"a","contact":"email"}`, []*http.Cookie{ada}, "Email · account user-1 (Ada)"},
		{"discord", `{"message":"a","contact":"discord"}`, []*http.Cookie{ada}, "Discord · account user-1 (Ada)"},
		{"no choice", `{"message":"a"}`, []*http.Cookie{ada}, ""},
		{"an unknown channel", `{"message":"a","contact":"fax"}`, []*http.Cookie{ada}, ""},
		{"not signed in", `{"message":"a","contact":"email"}`, nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s.sent = nil
			if w := post(h, tc.body, tc.cookies...); w.Code != http.StatusNoContent {
				t.Fatalf("status = %d: %s", w.Code, w.Body)
			}

			if got := field(s.sent[0], "Follow-up"); got != tc.want {
				t.Errorf("Follow-up = %q, want %q", got, tc.want)
			}
		})
	}

	// Without Identify, the choice is dropped.
	plain := feedback.New(feedback.Config{Site: "x", Sender: s})
	s.sent = nil
	post(plain, `{"message":"a","contact":"email"}`, ada)

	if got := field(s.sent[0], "Follow-up"); got != "" {
		t.Errorf("Follow-up without Identify = %q", got)
	}
}
