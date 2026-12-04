package lang

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"testing"
)

func setting() *Setting {
	return &Setting{
		Languages: []Language{{Code: "en"}, {Code: "de"}, {Code: "fr"}, {Code: "zh-Hans"}},
		Cookie:    "kf-lang",
	}
}

// TestPick checks the order of the sources of the language: the query, the
// cookie, Accept-Language, and the default.
func TestPick(t *testing.T) {
	cases := []struct {
		name, query, cookie, accept, want string
	}{
		{"default", "", "", "", "en"},
		{"accept", "", "", "de-DE,de;q=0.9,en;q=0.8", "de"},
		{"accept weight", "", "", "en;q=0.5, fr;q=0.9", "fr"},
		{"accept unknown", "", "", "ja,ko;q=0.9", "en"},
		{"accept script", "", "", "zh-hans-CN", "zh-Hans"},
		{"cookie over accept", "", "fr", "de", "fr"},
		{"unknown cookie", "", "xx", "de", "de"},
		{"query over cookie", "lang=de", "fr", "", "de"},
		{"unknown query", "lang=xx", "fr", "", "fr"},
		{"query case", "lang=DE", "", "", "de"},
	}
	for _, c := range cases {
		r := httptest.NewRequest(http.MethodGet, "/?"+c.query, nil)
		if c.cookie != "" {
			r.AddCookie(&http.Cookie{Name: "kf-lang", Value: c.cookie})
		}
		if c.accept != "" {
			r.Header.Set("Accept-Language", c.accept)
		}
		if got := setting().Pick(r); got != c.want {
			t.Errorf("%s: Pick = %q, want %q", c.name, got, c.want)
		}
	}
}

// TestAccepted checks the parse of Accept-Language.
func TestAccepted(t *testing.T) {
	got := Accepted("fr-CH, fr;q=0.9, en;q=0.8, de;q=0.7, *;q=0.5, it;q=0, x;q=bad")
	want := []string{"fr-CH", "fr", "en", "de"}
	if !slices.Equal(got, want) {
		t.Errorf("Accepted = %q, want %q", got, want)
	}
	if got := Accepted(""); len(got) != 0 {
		t.Errorf("Accepted(\"\") = %q", got)
	}
}

// TestURL checks the URL of a page in one language.
func TestURL(t *testing.T) {
	u, _ := url.Parse("/card/ancientbear-untamed?q=bear&lang=fr")
	s := setting()
	if got := s.URL(u, "de"); got != "/card/ancientbear-untamed?lang=de&q=bear" {
		t.Errorf("URL de = %q", got)
	}
	if got := s.URL(u, "en"); got != "/card/ancientbear-untamed?q=bear" {
		t.Errorf("URL en = %q", got)
	}
}

// TestLabel checks the dialog text of a language.
func TestLabel(t *testing.T) {
	cases := map[Language]string{
		{Code: "de"}:                 "Deutsch (de)",
		{Code: "fr", Name: "French"}: "French (fr)",
		{Code: "xx"}:                 "xx (xx)",
	}
	for l, want := range cases {
		if got := l.Label(); got != want {
			t.Errorf("Label(%+v) = %q, want %q", l, got, want)
		}
	}
}
