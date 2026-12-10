package feedback

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"strings"
)

// DefaultInboxURL is the feedback hook of the admin inbox of the login
// service.
const DefaultInboxURL = "https://admin.keyforge.cards/hooks/feedback"

// InboxURLEnv names the environment variable that replaces
// DefaultInboxURL. The value "off" turns the inbox off.
const InboxURLEnv = "FEEDBACK_INBOX_URL"

// The names of the fields that the handler adds to each message. The inbox
// gets their values as Message.Page and Message.FollowUp instead.
const (
	FieldPage     = "Page"
	FieldFollowUp = "Follow-up"
)

// metadataIdentity is the URL of the metadata server of Cloud Run that
// gives an ID token of the service account. format=full adds the email.
const metadataIdentity = "http://metadata.google.internal/computeMetadata/v1/instance/" +
	"service-accounts/default/identity"

// maxToken bounds the ID token from the metadata server.
const maxToken = 16 << 10

// Inbox posts each message to the admin inbox of the login service. The
// post has a Google ID token of the service account of the site, from the
// metadata server of Cloud Run. The login service checks the token and
// takes only the service accounts of its list. So the site needs no shared
// secret.
//
// A nil Inbox, or one with an empty URL, is not enabled.
type Inbox struct {
	// URL is the feedback hook, such as DefaultInboxURL.
	URL string
	// Audience is the audience of the ID token. "" means the origin of URL,
	// such as "https://admin.keyforge.cards".
	Audience string
	// Token returns an ID token for the audience. Nil means the metadata
	// server of Cloud Run.
	Token func(ctx context.Context, audience string) (string, error)
	HTTP  *http.Client
}

// NewInbox returns an Inbox for the hook URL.
func NewInbox(hook string) *Inbox { return &Inbox{URL: strings.TrimSpace(hook)} }

// Enabled reports whether i has a hook to post to.
func (i *Inbox) Enabled() bool { return i != nil && i.URL != "" }

// inboxField is one labeled value of an inbox post.
type inboxField struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// inboxPost is the JSON body of the hook.
type inboxPost struct {
	Site     string       `json:"site"`
	Title    string       `json:"title"`
	Body     string       `json:"body"`
	Page     string       `json:"page,omitempty"`
	Fields   []inboxField `json:"fields,omitempty"`
	Account  string       `json:"account,omitempty"`
	FollowUp string       `json:"follow_up,omitempty"`
}

// Send posts m to the inbox in one try.
func (i *Inbox) Send(ctx context.Context, m Message) error {
	if !i.Enabled() {
		return errors.New("no inbox configured")
	}

	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()

	token, err := i.token(ctx)
	if err != nil {
		return err
	}

	body, err := json.Marshal(inboxBody(m))
	if err != nil {
		return fmt.Errorf("encode the inbox post: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, i.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("the inbox URL: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := i.client().Do(req)
	if err != nil {
		return fmt.Errorf("post to the inbox: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxToken))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("the inbox returned %s", resp.Status)
	}

	return nil
}

// inboxBody makes the post of m. The page and the follow-up go in their
// own values, not in the fields.
func inboxBody(m Message) inboxPost {
	p := inboxPost{Site: m.Site, Title: m.Title, Body: m.Body, Page: m.Page}

	if m.Person != nil && m.FollowUp != "" {
		p.Account, p.FollowUp = m.Person.ID, m.FollowUp
	}

	for _, f := range m.Fields {
		if f.Name == FieldPage || f.Name == FieldFollowUp {
			continue
		}

		p.Fields = append(p.Fields, inboxField(f))
	}

	return p
}

func (i *Inbox) client() *http.Client {
	if i.HTTP != nil {
		return i.HTTP
	}

	return http.DefaultClient
}

// token returns an ID token for the audience.
func (i *Inbox) token(ctx context.Context) (string, error) {
	aud := i.Audience
	if aud == "" {
		u, err := url.Parse(i.URL)
		if err != nil || u.Host == "" {
			return "", errors.New("the inbox URL has no host")
		}

		aud = u.Scheme + "://" + u.Host
	}

	if i.Token != nil {
		return i.Token(ctx, aud)
	}

	return metadataToken(ctx, i.client(), aud)
}

// metadataToken asks the metadata server of Cloud Run for an ID token.
func metadataToken(ctx context.Context, c *http.Client, audience string) (string, error) {
	u := metadataIdentity + "?audience=" + url.QueryEscape(audience) + "&format=full"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return "", fmt.Errorf("the ID token request: %w", err)
	}

	req.Header.Set("Metadata-Flavor", "Google")

	resp, err := c.Do(req)
	if err != nil {
		return "", fmt.Errorf("the ID token: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, maxToken))
	if err != nil {
		return "", fmt.Errorf("read the ID token: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("the metadata server returned %s", resp.Status)
	}

	token := string(bytes.TrimSpace(raw))
	if token == "" {
		return "", errors.New("the metadata server gave an empty ID token")
	}

	return token, nil
}

// Alert sends each message with Sender. If Sender fails, Alert posts a
// short notice of the failure with Alarm, without the text of the message,
// and returns the error, so the reader sees that the message did not go.
type Alert struct {
	Sender Sender
	Alarm  Sender
	// Logger logs a failure of Sender. Nil means slog.Default().
	Logger *slog.Logger
}

// Enabled reports whether Sender is enabled.
func (a *Alert) Enabled() bool { return a != nil && enabled(a.Sender) }

// Send posts m with Sender. On a failure it posts the notice with Alarm.
func (a *Alert) Send(ctx context.Context, m Message) error {
	if !a.Enabled() {
		return errors.New("no sender is enabled")
	}

	err := a.Sender.Send(ctx, m)
	if err == nil {
		return nil
	}

	log := a.Logger
	if log == nil {
		log = slog.Default()
	}

	log.Error("feedback: the message was not sent", "error", err)

	if enabled(a.Alarm) {
		if aerr := a.Alarm.Send(ctx, failureNotice(m, err)); aerr != nil {
			log.Error("feedback: the failure notice was not sent", "error", aerr)
		}
	}

	return err
}

// failureNotice is the notice of a message that the inbox did not save. It
// has the site and the error, but not the text or the fields of the
// message.
func failureNotice(m Message, err error) Message {
	return Message{
		Site:  m.Site,
		Title: "Feedback not saved",
		Body: "A feedback message on " + m.Site + " was not saved to the admin inbox. " +
			"The reader saw an error. Error: " + err.Error(),
	}
}

func enabled(s Sender) bool { return s != nil && s.Enabled() }

// cloudRun reports whether the process runs on Cloud Run. Cloud Run sets
// K_SERVICE.
func cloudRun() bool { return os.Getenv("K_SERVICE") != "" }

// NewSender returns the Sender of a keyforge.cards site:
//
//   - On Cloud Run: the admin inbox (DefaultInboxURL). If the inbox fails,
//     the Discord webhook gets a short notice of the failure (Alert).
//   - Elsewhere, such as local work and tests: the Discord webhook only. An
//     empty webhook turns it off.
//
// FEEDBACK_INBOX_URL replaces the inbox URL, also outside Cloud Run. The
// value "off" turns the inbox off.
func NewSender(webhook string) Sender {
	discord := NewDiscord(webhook)

	hook := strings.TrimSpace(os.Getenv(InboxURLEnv))

	switch {
	case hook == "off":
		return discord
	case hook == "" && !cloudRun():
		return discord
	case hook == "":
		hook = DefaultInboxURL
	}

	return &Alert{Sender: NewInbox(hook), Alarm: discord}
}
