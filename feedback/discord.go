package feedback

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Discord's documented embed limits. Over one, the whole request fails.
const (
	maxTitle       = 256
	maxDescription = 4096
	maxFieldName   = 256
	maxFieldValue  = 1024
)

// DefaultColor is the color bar of an embed: the KeyForge orange of the
// default theme.
const DefaultColor = 0xF5A623

// The retries of one Send.
const (
	attemptTimeout = 10 * time.Second
	attempts       = 3
)

// Field is one labeled value in a message.
type Field struct {
	Name  string
	Value string
}

// Message is one post.
type Message struct {
	Title  string
	Body   string
	Fields []Field
	// Site is the host of the site, such as "gallery.keyforge.cards".
	Site string
	// Page is the page URL of the message, or "". Fields has it too, as
	// FieldPage.
	Page string
	// FollowUp is FollowUpEmail or FollowUpDiscord, and Person is the reader
	// who asks for the follow-up. Fields has them too, as FieldFollowUp.
	FollowUp string
	Person   *Person
}

// Sender posts a message. NewSender gives the Sender of a site: Inbox, with
// a notice to Discord if it fails (Alert). A test or a site can use another one.
type Sender interface {
	// Enabled reports whether the sender has a place to post to.
	Enabled() bool
	// Send posts m.
	Send(ctx context.Context, m Message) error
}

// Discord posts to one Discord channel webhook. A nil Discord, or one with
// an empty URL, is not enabled. The webhook URL is a bearer credential, so
// it never appears in an error.
type Discord struct {
	URL  string
	HTTP *http.Client
	// Backoff is the wait before retry n. Nil means n seconds.
	Backoff func(n int) time.Duration
	// Color is the color bar of the embed. Zero means DefaultColor.
	Color int
	// Now is the clock of the embed time stamp. Nil means time.Now.
	Now func() time.Time
}

// NewDiscord returns a Discord for the webhook URL. It removes the spaces
// around the URL. An empty URL gives a Discord that is not enabled.
func NewDiscord(webhook string) *Discord {
	return &Discord{URL: strings.TrimSpace(webhook)}
}

// Enabled reports whether d has a webhook to post to.
func (d *Discord) Enabled() bool { return d != nil && d.URL != "" }

type payload struct {
	Embeds          []embed         `json:"embeds"`
	AllowedMentions allowedMentions `json:"allowed_mentions"`
}

// allowedMentions with an empty Parse stops Discord acting on an @everyone
// in a message. A message is text from a reader, so it is not trusted.
type allowedMentions struct {
	Parse []string `json:"parse"`
}

type embed struct {
	Title       string       `json:"title"`
	Description string       `json:"description,omitempty"`
	Color       int          `json:"color"`
	Timestamp   string       `json:"timestamp"`
	Fields      []embedField `json:"fields,omitempty"`
}

type embedField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

// Send posts m as one embed. It tries again after a timeout, a 429 or a
// 5xx, up to three tries in all.
func (d *Discord) Send(ctx context.Context, m Message) error {
	if !d.Enabled() {
		return errors.New("no Discord webhook configured")
	}

	now := time.Now
	if d.Now != nil {
		now = d.Now
	}

	body, err := json.Marshal(d.build(m, now()))
	if err != nil {
		return fmt.Errorf("encode the Discord payload: %w", err)
	}

	var last error

	for attempt := range attempts {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(d.backoff(attempt)):
			}
		}

		retry, err := d.post(ctx, body)
		if err == nil {
			return nil
		}

		last = err
		if !retry {
			return err
		}
	}

	return last
}

func (d *Discord) backoff(n int) time.Duration {
	if d.Backoff != nil {
		return d.Backoff(n)
	}

	return time.Duration(n) * time.Second
}

// post sends one try. retry reports whether another try can work.
func (d *Discord) post(ctx context.Context, body []byte) (retry bool, err error) {
	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.URL, bytes.NewReader(body))
	if err != nil {
		return false, scrub(err, d.URL)
	}

	req.Header.Set("Content-Type", "application/json")

	client := d.HTTP
	if client == nil {
		client = http.DefaultClient
	}

	resp, err := client.Do(req)
	if err != nil {
		return true, scrub(err, d.URL)
	}

	defer func() { _ = resp.Body.Close() }()

	switch {
	case resp.StatusCode >= 200 && resp.StatusCode < 300:
		return false, nil
	case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500:
		return true, fmt.Errorf("the webhook host returned %s", resp.Status)
	default:
		return false, fmt.Errorf("the webhook host returned %s", resp.Status)
	}
}

func (d *Discord) build(m Message, now time.Time) payload {
	color := d.Color
	if color == 0 {
		color = DefaultColor
	}

	e := embed{
		Title:       truncate(m.Title, maxTitle),
		Description: truncate(m.Body, maxDescription),
		Color:       color,
		Timestamp:   now.UTC().Format(time.RFC3339),
	}

	for _, f := range m.Fields {
		// Discord refuses an empty field value.
		value := truncate(f.Value, maxFieldValue)
		if value == "" {
			value = "-"
		}

		e.Fields = append(
			e.Fields,
			embedField{Name: truncate(f.Name, maxFieldName), Value: value, Inline: true},
		)
	}

	return payload{Embeds: []embed{e}, AllowedMentions: allowedMentions{Parse: []string{}}}
}

// scrub removes the webhook URL from an error. net/http puts the full URL in
// each transport error, and the path holds the token.
func scrub(err error, secret string) error {
	return errors.New(strings.ReplaceAll(err.Error(), secret, "<webhook>"))
}

// truncate cuts s to at most n characters, as Discord counts them.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n-3]) + "..."
}

// DefaultSecretsPath is where the cloud-run-app module of infrastructure
// mounts the secrets of a Cloud Run service, as one JSON object.
const DefaultSecretsPath = "/secrets/config.json"

// ReadWebhook returns DISCORD_WEBHOOK from the secrets file at path, without
// the spaces around it. It returns "" if the file does not exist.
func ReadWebhook(path string) (string, error) {
	root, err := os.OpenRoot(filepath.Dir(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("open the secrets directory of %s: %w", path, err)
	}

	defer func() { _ = root.Close() }()

	raw, err := root.ReadFile(filepath.Base(path))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}

	if err != nil {
		return "", fmt.Errorf("read the secrets file %s: %w", path, err)
	}

	var s struct {
		Webhook string `json:"DISCORD_WEBHOOK"`
	}
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", fmt.Errorf("parse the secrets file %s: %w", path, err)
	}

	return strings.TrimSpace(s.Webhook), nil
}
