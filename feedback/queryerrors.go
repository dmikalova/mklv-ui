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
	"os"
	"strings"
	"sync"
	"time"
)

// DefaultQueryErrorsURL is the search error hook of the admin hub of the
// login service.
const DefaultQueryErrorsURL = "https://admin.keyforge.cards/hooks/query-errors"

// QueryErrorsURLEnv names the environment variable that replaces
// DefaultQueryErrorsURL. The value "off" turns the reports off.
const QueryErrorsURLEnv = "QUERY_ERRORS_URL"

// The limits of the counts that a QueryErrors keeps between two posts.
const (
	maxQueryErrorKinds = 200
	maxQueryExample    = 300
	queryErrorsEvery   = 5 * time.Minute
)

// QueryErrors counts the search errors of a site and posts the counts to
// the admin hub every few minutes. The post has the Google ID token of the
// service account of the site, as the Inbox post has. A nil QueryErrors
// counts nothing.
type QueryErrors struct {
	// Site is the host of the site, such as "decks.keyforge.cards".
	Site string
	// Post sends the counts. NewQueryErrors sets an Inbox-style post to the
	// hook.
	Post func(ctx context.Context, body []byte) error
	Log  *slog.Logger

	mu     sync.Mutex
	counts map[string]*queryError
	order  []string
}

type queryError struct {
	Message string `json:"message"`
	Count   int    `json:"count"`
	Example string `json:"example,omitempty"`
}

// NewQueryErrors returns the QueryErrors of a keyforge.cards site. It posts
// to DefaultQueryErrorsURL on Cloud Run, or to QUERY_ERRORS_URL. It returns
// nil outside Cloud Run without QUERY_ERRORS_URL, and for "off".
func NewQueryErrors(site string, log *slog.Logger) *QueryErrors {
	hook := strings.TrimSpace(os.Getenv(QueryErrorsURLEnv))

	switch {
	case hook == "off", hook == "" && !cloudRun():
		return nil
	case hook == "":
		hook = DefaultQueryErrorsURL
	}

	in := NewInbox(hook)

	return &QueryErrors{Site: site, Log: log, Post: in.post}
}

// Add counts one error of a search that a person sent. The message is the
// error text of the query parser, and query is the search.
func (q *QueryErrors) Add(message, query string) {
	message = strings.TrimSpace(message)
	if q == nil || message == "" {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	if q.counts == nil {
		q.counts = map[string]*queryError{}
	}

	e, ok := q.counts[message]
	if !ok {
		if len(q.counts) >= maxQueryErrorKinds {
			return
		}

		e = &queryError{Message: message}
		q.counts[message] = e
		q.order = append(q.order, message)
	}

	e.Count++
	e.Example = clipRunes(query, maxQueryExample)
}

// Run posts the counts every few minutes until ctx ends, and one last time
// after that.
func (q *QueryErrors) Run(ctx context.Context) {
	if q == nil {
		return
	}

	t := time.NewTicker(queryErrorsEvery)
	defer t.Stop()

	for {
		select {
		case <-t.C:
			q.flush(ctx)
		case <-ctx.Done():
			// The request context is gone, so the last post gets its own.
			last, cancel := context.WithTimeout(context.WithoutCancel(ctx), attemptTimeout)
			q.flush(last)
			cancel()

			return
		}
	}
}

// Flush posts the counts now. The counts of a failed post are lost: they
// are a trend, not a record.
func (q *QueryErrors) Flush(ctx context.Context) error {
	if q == nil {
		return nil
	}

	q.mu.Lock()
	errs := make([]queryError, 0, len(q.order))

	for _, m := range q.order {
		errs = append(errs, *q.counts[m])
	}

	q.counts, q.order = nil, nil
	q.mu.Unlock()

	if len(errs) == 0 {
		return nil
	}

	body, err := json.Marshal(struct {
		Site   string       `json:"site"`
		Errors []queryError `json:"errors"`
	}{q.Site, errs})
	if err != nil {
		return fmt.Errorf("encode the search errors: %w", err)
	}

	return q.Post(ctx, body)
}

func (q *QueryErrors) flush(ctx context.Context) {
	if err := q.Flush(ctx); err != nil && q.Log != nil {
		q.Log.Warn("post the search errors", "error", err)
	}
}

// post sends a JSON body to the hook with an ID token, in one try.
func (i *Inbox) post(ctx context.Context, body []byte) error {
	if !i.Enabled() {
		return errors.New("no hook configured")
	}

	ctx, cancel := context.WithTimeout(ctx, attemptTimeout)
	defer cancel()

	token, err := i.token(ctx)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, i.URL, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("the hook URL: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := i.client().Do(req)
	if err != nil {
		return fmt.Errorf("post to the hook: %w", err)
	}

	defer func() { _ = resp.Body.Close() }()

	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxToken))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("the hook returned %s", resp.Status)
	}

	return nil
}

func clipRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}

	return string(r[:n-1]) + "…"
}
