package feedback

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type queryErrorsPost struct {
	Site   string       `json:"site"`
	Errors []queryError `json:"errors"`
}

// TestQueryErrorsFlush checks that the counts of one message add up, keep
// the last example, and go in one post with the ID token.
func TestQueryErrorsFlush(t *testing.T) {
	var (
		got  queryErrorsPost
		auth string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth = r.Header.Get("Authorization")
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("bad body: %v", err)
		}

		w.WriteHeader(http.StatusNoContent)
	}))
	defer srv.Close()

	in := &Inbox{
		URL:   srv.URL + "/hooks/query-errors",
		Token: func(context.Context, string) (string, error) { return "tok", nil },
	}
	q := &QueryErrors{Site: "decks.keyforge.cards", Post: in.post}

	q.Add(`unknown field "hosue"`, "hosue:dis")
	q.Add(`unknown field "hosue"`, "hosue:logos")
	q.Add("expected a term", "troll or")
	q.Add("  ", "ignored")

	if err := q.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	if auth != "Bearer tok" || got.Site != "decks.keyforge.cards" || len(got.Errors) != 2 {
		t.Fatalf("post %q %+v", auth, got)
	}

	if e := got.Errors[0]; e.Count != 2 || e.Example != "hosue:logos" {
		t.Fatalf("the counts add up and keep the last example: %+v", e)
	}

	got = queryErrorsPost{}
	if err := q.Flush(context.Background()); err != nil || got.Site != "" {
		t.Fatalf("a flush with no new errors posts nothing: %v %+v", err, got)
	}
}

func TestQueryErrorsLimits(t *testing.T) {
	var body []byte

	q := &QueryErrors{Site: "s", Post: func(_ context.Context, b []byte) error {
		body = b

		return nil
	}}

	for i := range maxQueryErrorKinds + 5 {
		q.Add(strings.Repeat("m", i+1), strings.Repeat("q", 1000))
	}

	if err := q.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}

	var got queryErrorsPost
	if err := json.Unmarshal(body, &got); err != nil {
		t.Fatal(err)
	}

	if len(got.Errors) != maxQueryErrorKinds ||
		len([]rune(got.Errors[0].Example)) != maxQueryExample {
		t.Fatalf("kinds %d, example %d", len(got.Errors), len([]rune(got.Errors[0].Example)))
	}

	var none *QueryErrors

	none.Add("x", "y")

	if err := none.Flush(context.Background()); err != nil {
		t.Fatal(err)
	}
}

func TestNewQueryErrors(t *testing.T) {
	t.Setenv("K_SERVICE", "")
	t.Setenv(QueryErrorsURLEnv, "")

	if NewQueryErrors("s", nil) != nil {
		t.Fatal("outside Cloud Run without a URL, the reports are off")
	}

	t.Setenv("K_SERVICE", "decks")

	if NewQueryErrors("s", nil) == nil {
		t.Fatal("on Cloud Run, the reports go to the default hook")
	}

	t.Setenv(QueryErrorsURLEnv, "off")

	if NewQueryErrors("s", nil) != nil {
		t.Fatal(`"off" turns the reports off`)
	}
}
