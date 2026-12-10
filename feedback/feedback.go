// Package feedback takes the messages of a site's feedback form and sends
// them to the admin inbox of the login service (Inbox), or to a Discord
// channel (Discord). NewSender picks the sender of a keyforge.cards site.
//
// A site makes one Handler and routes the form to it:
//
//	fb := feedback.New(feedback.Config{
//		Site:   "gallery.keyforge.cards",
//		Sender: feedback.NewSender(webhook),
//	})
//	if fb.Enabled() {
//		mux.Handle("POST /api/feedback", fb)
//	}
//
// The form posts a JSON object: the message, the page URL and other string
// fields, such as the day on the page. The script assets.Feedback sends it.
// The handler does these steps in order:
//
//  1. It refuses the post with 503 if the handler is not enabled.
//  2. It answers a post with the honeypot field as if it worked. People do
//     not see that field, so only bots fill it.
//  3. It checks the length of the message and the limit of the client IP.
//  4. If Config.Store is set, it stores the message. Then a failed send is
//     logged, and the reader gets a success: the message is safe.
//  5. It sends the message to the Sender.
//
// Config.Describe adds the fields of a site to the message, such as the day
// or the board. Config.Respond writes the answer. The default answer is 204,
// or a JSON error {"error": "..."} that the page shows.
package feedback

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/dmikalova/mklv-ui/localday"
	"github.com/dmikalova/mklv-ui/ratelimit"
)

// The defaults of Config.
const (
	// DefaultMaxMessage is the longest message in characters. A Discord
	// message takes 2000 characters, and the post adds a heading and fields.
	DefaultMaxMessage = 1500
	// DefaultMessageField is the JSON field of the message.
	DefaultMessageField = "message"
	// DefaultHoneypotField is the JSON field that only bots fill.
	DefaultHoneypotField = "website"
	// DefaultEvery and DefaultBurst are the limit of each client IP: five
	// messages, then one each two minutes.
	DefaultEvery = 2 * time.Minute
	DefaultBurst = 5
)

// The other limits of one post.
const (
	// maxBody bounds the request body.
	maxBody = 8 << 10
	// maxPage is the longest page URL that the post keeps.
	maxPage = 300
	// sendTimeout bounds the store and the send. They continue after the
	// reader leaves.
	sendTimeout = 15 * time.Second
	// dateLayout is how a day is written.
	dateLayout = "2006-01-02"
)

// Store keeps the messages. It is optional: a site with a database stores
// each message, so a failed send loses nothing.
type Store interface {
	// Add stores s and returns its ID.
	Add(ctx context.Context, s Submission) (int64, error)
	// MarkSent records that the Sender took message id.
	MarkSent(ctx context.Context, id int64) error
}

// FollowUpField is the JSON field of the follow-up choice: FollowUpEmail or
// FollowUpDiscord. The handler takes it only from a reader that
// Config.Identify knows.
const FollowUpField = "contact"

// The follow-up channels.
const (
	FollowUpEmail   = "email"
	FollowUpDiscord = "discord"
)

// Person is a signed-in reader.
type Person struct {
	// ID is the account ID in the account service.
	ID   string
	Name string
}

// Submission is one message after the checks.
type Submission struct {
	// Message is the text, without the spaces around it.
	Message string
	// Page is a page URL of the site, or "".
	Page string
	// Values holds the other string fields of the post, such as "date" or
	// "board". The values are not checked.
	Values map[string]string
	// FollowUp is FollowUpEmail or FollowUpDiscord when a signed-in reader
	// asks for a follow-up, or "".
	FollowUp string
	// Person is the reader who asks for the follow-up, or nil.
	Person *Person
	// Fields holds the fields of Config.Describe.
	Fields []Field
}

// Problem is the reason that a post did not go through. ProblemNone is a
// success.
type Problem int

// The problems.
const (
	ProblemNone Problem = iota
	// ProblemOff: the handler is not enabled.
	ProblemOff
	// ProblemBadRequest: the body is not a JSON object.
	ProblemBadRequest
	// ProblemEmpty: the message is empty.
	ProblemEmpty
	// ProblemTooLong: the message is longer than Config.MaxMessage.
	ProblemTooLong
	// ProblemTooMany: the client IP sent too many messages.
	ProblemTooMany
	// ProblemStore: Config.Store failed.
	ProblemStore
	// ProblemSend: the Sender failed and no Store keeps the message.
	ProblemSend
)

// Status returns the HTTP status of the default answer.
func (p Problem) Status() int {
	switch p {
	case ProblemNone:
		return http.StatusNoContent
	case ProblemOff:
		return http.StatusServiceUnavailable
	case ProblemBadRequest, ProblemEmpty, ProblemTooLong:
		return http.StatusBadRequest
	case ProblemTooMany:
		return http.StatusTooManyRequests
	case ProblemStore:
		return http.StatusInternalServerError
	default:
		return http.StatusBadGateway
	}
}

// Result is the outcome of one post.
type Result struct {
	Problem Problem
	// Message is the default text for the reader, or "" for a success.
	Message string
	// ID is the ID from Config.Store, or 0.
	ID int64
}

// Config configures a Handler.
type Config struct {
	// Site is the host name of the site, such as "gallery.keyforge.cards".
	// The title of a message and the page check use it.
	Site string
	// Title is the title of a message. The default is "<Site> feedback". A
	// stored message gets " #<ID>" after it.
	Title string
	// Sender posts the messages. Nil or not enabled: the handler only
	// stores, or it is off if Store is nil too.
	Sender Sender
	// Store keeps the messages. Optional.
	Store Store
	// Describe returns the fields of the site for a message, such as the
	// day. Optional.
	Describe func(r *http.Request, s Submission) []Field
	// Identify returns the signed-in reader of a post, from a session that
	// the server checks. Optional. With it, a signed-in reader can ask for a
	// follow-up (FollowUpField). The message then names the account, so the
	// maintainer finds the address in the account service. The message never
	// has the address.
	Identify func(r *http.Request) (Person, bool)
	// Respond writes the answer. The default is RespondJSON.
	Respond func(w http.ResponseWriter, r *http.Request, res Result)
	// Origins holds the URL prefixes of the pages that a message can name.
	// The default is "https://<Site>/" and "http://localhost".
	Origins []string
	// MaxMessage is the longest message in characters. The default is
	// DefaultMaxMessage.
	MaxMessage int
	// MessageField and HoneypotField are the JSON fields of the message and
	// of the honeypot. The defaults are DefaultMessageField and
	// DefaultHoneypotField.
	MessageField  string
	HoneypotField string
	// Every and Burst are the limit of each client IP. The defaults are
	// DefaultEvery and DefaultBurst.
	Every time.Duration
	Burst int
	// Logger logs the failures. The default is slog.Default().
	Logger *slog.Logger
	// Now is the clock. The default is time.Now.
	Now func() time.Time
}

// Handler is the POST route of the feedback form.
type Handler struct {
	cfg    Config
	bucket *ratelimit.Bucket
}

// New returns the handler of cfg with the defaults filled in.
func New(cfg Config) *Handler {
	if cfg.Title == "" {
		cfg.Title = cfg.Site + " feedback"
	}

	if cfg.Respond == nil {
		cfg.Respond = RespondJSON
	}

	if cfg.Origins == nil {
		cfg.Origins = []string{"https://" + cfg.Site + "/", "http://localhost"}
	}

	if cfg.MaxMessage <= 0 {
		cfg.MaxMessage = DefaultMaxMessage
	}

	if cfg.MessageField == "" {
		cfg.MessageField = DefaultMessageField
	}

	if cfg.HoneypotField == "" {
		cfg.HoneypotField = DefaultHoneypotField
	}

	if cfg.Every <= 0 {
		cfg.Every = DefaultEvery
	}

	if cfg.Burst <= 0 {
		cfg.Burst = DefaultBurst
	}

	if cfg.Logger == nil {
		cfg.Logger = slog.Default()
	}

	if cfg.Now == nil {
		cfg.Now = time.Now
	}

	return &Handler{cfg: cfg, bucket: ratelimit.NewBucket(cfg.Every, cfg.Burst)}
}

// Enabled reports whether the form can take messages: the Sender is
// enabled, or a Store keeps them.
func (h *Handler) Enabled() bool {
	return h != nil && (h.sends() || h.cfg.Store != nil)
}

func (h *Handler) sends() bool { return h.cfg.Sender != nil && h.cfg.Sender.Enabled() }

// MaxMessage returns the longest message in characters, for the maxlength
// of the form.
func (h *Handler) MaxMessage() int { return h.cfg.MaxMessage }

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	h.cfg.Respond(w, r, h.handle(r))
}

// handle runs the steps of one post.
func (h *Handler) handle(r *http.Request) Result {
	if !h.Enabled() {
		return h.result(ProblemOff)
	}

	var body map[string]any
	if err := json.NewDecoder(io.LimitReader(r.Body, maxBody)).Decode(&body); err != nil {
		return h.result(ProblemBadRequest)
	}

	values := map[string]string{}

	for k, v := range body {
		if s, ok := v.(string); ok {
			values[k] = s
		}
	}

	if values[h.cfg.HoneypotField] != "" {
		return h.result(ProblemNone)
	}

	msg := strings.TrimSpace(values[h.cfg.MessageField])

	switch {
	case msg == "":
		return h.result(ProblemEmpty)
	case utf8.RuneCountInString(msg) > h.cfg.MaxMessage:
		return h.result(ProblemTooLong)
	case !h.bucket.AllowRequest(r, h.cfg.Now()):
		return h.result(ProblemTooMany)
	}

	delete(values, h.cfg.MessageField)
	delete(values, h.cfg.HoneypotField)

	s := Submission{Message: msg, Page: h.page(values["page"]), Values: values}
	delete(values, "page")
	h.followUp(r, values, &s)

	if h.cfg.Describe != nil {
		s.Fields = h.cfg.Describe(r, s)
	}

	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), sendTimeout)
	defer cancel()

	if h.cfg.Store == nil {
		if err := h.send(ctx, 0, s); err != nil {
			h.cfg.Logger.Error("send feedback", "error", err)

			return h.result(ProblemSend)
		}

		return h.result(ProblemNone)
	}

	id, err := h.cfg.Store.Add(ctx, s)
	if err != nil {
		h.cfg.Logger.Error("store feedback", "error", err)

		return h.result(ProblemStore)
	}

	res := h.result(ProblemNone)
	res.ID = id

	if !h.sends() {
		return res
	}

	if err := h.send(ctx, id, s); err != nil {
		h.cfg.Logger.Error("send feedback", "error", err, "id", id)

		return res
	}

	if err := h.cfg.Store.MarkSent(ctx, id); err != nil {
		h.cfg.Logger.Error("mark feedback sent", "error", err, "id", id)
	}

	return res
}

// send posts s. id is the ID of a stored message, or 0.
func (h *Handler) send(ctx context.Context, id int64, s Submission) error {
	title := h.cfg.Title
	if id != 0 {
		title += " #" + strconv.FormatInt(id, 10)
	}

	var fields []Field
	if s.Page != "" {
		fields = append(fields, Field{Name: FieldPage, Value: s.Page})
	}

	if s.Person != nil {
		fields = append(fields, Field{
			Name:  FieldFollowUp,
			Value: followUpNames[s.FollowUp] + " · account " + s.Person.ID + " (" + s.Person.Name + ")",
		})
	}

	return h.cfg.Sender.Send(ctx, Message{
		Title:    title,
		Body:     s.Message,
		Fields:   append(fields, s.Fields...),
		Site:     h.cfg.Site,
		Page:     s.Page,
		FollowUp: s.FollowUp,
		Person:   s.Person,
	})
}

// followUpNames are the names of the follow-up channels in a message.
var followUpNames = map[string]string{FollowUpEmail: "Email", FollowUpDiscord: "Discord"}

// followUp takes the follow-up choice out of values. It keeps the choice
// only for a reader that Config.Identify knows.
func (h *Handler) followUp(r *http.Request, values map[string]string, s *Submission) {
	choice := values[FollowUpField]
	delete(values, FollowUpField)

	if _, ok := followUpNames[choice]; !ok || h.cfg.Identify == nil {
		return
	}

	if p, ok := h.cfg.Identify(r); ok && p.ID != "" {
		s.FollowUp, s.Person = choice, &p
	}
}

// result returns the result of p with the default text.
func (h *Handler) result(p Problem) Result {
	return Result{Problem: p, Message: h.text(p)}
}

// text returns the default text of p for the reader.
func (h *Handler) text(p Problem) string {
	switch p {
	case ProblemNone:
		return ""
	case ProblemOff:
		return "feedback is off"
	case ProblemBadRequest:
		return "bad request"
	case ProblemEmpty, ProblemTooLong:
		return fmt.Sprintf("write 1 to %d characters", h.cfg.MaxMessage)
	case ProblemTooMany:
		return "too much feedback: try again later"
	default:
		return "the feedback did not send"
	}
}

// page keeps a page URL of the site, or "".
func (h *Handler) page(u string) string {
	u = strings.TrimSpace(u)

	ok := false

	for _, o := range h.cfg.Origins {
		if strings.HasPrefix(u, o) {
			ok = true

			break
		}
	}

	if !ok {
		return ""
	}

	if len(u) > maxPage {
		u = strings.ToValidUTF8(u[:maxPage], "")
	}

	return u
}

// RespondJSON is the default answer: 204 for a success, or the status of
// the problem with a JSON error {"error": "..."}.
func RespondJSON(w http.ResponseWriter, _ *http.Request, res Result) {
	if res.Problem == ProblemNone {
		w.WriteHeader(http.StatusNoContent)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(res.Problem.Status())
	_ = json.NewEncoder(w).Encode(map[string]string{"error": res.Message})
}

// Day returns a Describe function that adds the day on the page as a field
// called name, such as "Day". The day is the post field key if it is a
// YYYY-MM-DD date. Else it is the local day of the reader from the tz
// cookie, at now.
func Day(name, key string, now func() time.Time) func(*http.Request, Submission) []Field {
	if now == nil {
		now = time.Now
	}

	return func(r *http.Request, s Submission) []Field {
		if t, err := time.Parse(dateLayout, strings.TrimSpace(s.Values[key])); err == nil {
			return []Field{{Name: name, Value: t.Format(dateLayout)}}
		}

		day := localday.Today(now(), localday.Zone(r))

		return []Field{{Name: name, Value: day.Format(dateLayout)}}
	}
}
