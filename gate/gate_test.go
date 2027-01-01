package gate_test

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/gate"
	"github.com/dmikalova/mklv-ui/robots"
)

const (
	chrome  = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/150.0.0.0 Safari/537.36"
	discord = "Mozilla/5.0 (compatible; Discordbot/2.0; +https://discordapp.com)"
	google  = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
	crawler = "Mozilla/5.0 AppleWebKit/537.36 (KHTML, like Gecko; compatible; SomeBot/1.0; +https://example.com)"

	session = "session"
)

var config = gate.Config{
	Title:  "A <Site>",
	Task:   "see the <cards>",
	Domain: "example.com",
	Pass:   []string{session},
	Level: func(r *http.Request) gate.Level {
		switch {
		case r.URL.Path == "/search":
			return gate.Scripts
		case strings.HasPrefix(r.URL.Path, "/card/"):
			return gate.ScriptsOrEngine
		}

		return gate.Open
	},
}

func ok(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok") }

func send(h http.Handler, method, target, agent, cookie, value string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, target, nil)
	r.Header.Set("User-Agent", agent)

	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: cookie, Value: value})
	}

	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)

	return w
}

// TestWrap checks which clients pass at each level.
func TestWrap(t *testing.T) {
	h := gate.Wrap(http.HandlerFunc(ok), config)

	for _, c := range []struct {
		name, method, target, agent, cookie, value string
		stopped                                    bool
	}{
		{"browser without the cookie", http.MethodGet, "/search?q=a", chrome, "", "", true},
		{"no agent", http.MethodGet, "/search", "", "", "", true},
		{"crawler", http.MethodGet, "/card/a", crawler, "", "", true},
		{"search engine on a Scripts page", http.MethodGet, "/search", google, "", "", true},
		{"empty cookie", http.MethodGet, "/search", chrome, gate.Cookie, "", true},
		{"another cookie", http.MethodGet, "/search", chrome, "theme", "dark", true},
		{"head", http.MethodHead, "/search", chrome, "", "", true},
		{"cookie", http.MethodGet, "/search", chrome, gate.Cookie, "1", false},
		{"cookie on an engine page", http.MethodGet, "/card/a", chrome, gate.Cookie, "1", false},
		{"pass cookie", http.MethodGet, "/search", chrome, session, "x", false},
		{"preview bot", http.MethodGet, "/search", discord, "", "", false},
		{"preview bot on an engine page", http.MethodGet, "/card/a", discord, "", "", false},
		{"search engine on an engine page", http.MethodGet, "/card/a", google, "", "", false},
		{"open page", http.MethodGet, "/", crawler, "", "", false},
		{"post", http.MethodPost, "/search", crawler, "", "", false},
	} {
		w := send(h, c.method, c.target, c.agent, c.cookie, c.value)
		if got := w.Code == http.StatusForbidden; got != c.stopped {
			t.Errorf("%s: status %d, stopped %t, want %t", c.name, w.Code, got, c.stopped)
		}

		if !c.stopped {
			continue
		}

		if cc := w.Header().Get("Cache-Control"); cc != "no-store" {
			t.Errorf("%s: Cache-Control %q, want no-store", c.name, cc)
		}

		if tag := w.Header().Get("X-Robots-Tag"); tag != robots.TagNoIndex {
			t.Errorf("%s: X-Robots-Tag %q", c.name, tag)
		}

		if head := c.method == http.MethodHead; head != (w.Body.Len() == 0) {
			t.Errorf("%s: %d bytes, HEAD %t", c.name, w.Body.Len(), head)
		}
	}
}

// TestEveryAgent checks each name of the two lists against the levels.
func TestEveryAgent(t *testing.T) {
	h := gate.Wrap(http.HandlerFunc(ok), config)

	for _, a := range gate.PreviewAgents {
		for _, target := range []string{"/search", "/card/a"} {
			if w := send(
				h,
				http.MethodGet,
				target,
				"X "+strings.ToUpper(a)+"/1",
				"",
				"",
			); w.Code != http.StatusOK {
				t.Errorf("%s on %s: status %d", a, target, w.Code)
			}
		}
	}

	for _, a := range gate.SearchAgents {
		if w := send(
			h,
			http.MethodGet,
			"/card/a",
			"X "+strings.ToUpper(a)+"/1",
			"",
			"",
		); w.Code != http.StatusOK {
			t.Errorf("%s on an engine page: status %d", a, w.Code)
		}

		if w := send(h, http.MethodGet, "/search", a, "", ""); w.Code != http.StatusForbidden {
			t.Errorf("%s on a Scripts page: status %d", a, w.Code)
		}
	}
}

// TestNoLevel checks that a gate without a Level func stops nothing.
func TestNoLevel(t *testing.T) {
	h := gate.Wrap(http.HandlerFunc(ok), gate.Config{})

	if w := send(h, http.MethodGet, "/search", crawler, "", ""); w.Code != http.StatusOK {
		t.Errorf("status %d, want 200", w.Code)
	}
}

// TestPage checks that the gate page is small, is not for an index, holds
// the texts of the site as text, and goes on only when the cookie is set.
func TestPage(t *testing.T) {
	body := string(gate.Page(config))

	for _, want := range []string{
		"<title>A &lt;Site&gt;</title>",
		"Turn on JavaScript to see the &lt;cards&gt;.",
		"Turn on cookies to see the &lt;cards&gt;.",
		`data-domain="example.com"`,
		`content="noindex, nofollow"`,
		"<noscript>",
		gate.Cookie + "=1; path=/; max-age=31536000; samesite=lax",
		`"; domain=" + d`,
		`"; secure"`,
		"(^|; )" + gate.Cookie + "=1",
		"location.reload()",
		`location.pathname !== "` + gate.RedirectPath + `"`,
		"location.hash",
		"location.replace",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("gate page has no %q", want)
		}
	}

	if strings.Contains(body, "__") {
		t.Error("gate page has a placeholder")
	}

	if len(body) > 1024 {
		t.Errorf("gate page is %d bytes, want at most 1024", len(body))
	}

	if got := string(
		gate.Page(gate.Config{}),
	); !strings.Contains(
		got,
		"Turn on JavaScript to see the page.",
	) {
		t.Error("a page without a task has no default text")
	}
}

// TestRedirect checks that the page for an edge is a plain 200 that the
// edge can keep.
func TestRedirect(t *testing.T) {
	w := send(gate.Redirect(config), http.MethodGet, gate.RedirectPath, crawler, "", "")

	if w.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", w.Code)
	}

	if cc := w.Header().Get("Cache-Control"); cc != gate.RedirectCacheControl {
		t.Errorf("Cache-Control %q", cc)
	}

	if len(w.Result().Cookies()) != 0 {
		t.Error("the server sets a cookie, so an edge cannot keep the page")
	}

	if w.Body.String() != string(gate.Page(config)) {
		t.Error("the page is not the gate page")
	}
}

// TestScript checks that the script of the sites writes the same cookie as
// the gate page.
func TestScript(t *testing.T) {
	b, err := fs.ReadFile(assets.FS, strings.TrimPrefix(assets.Gate, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	js := string(b)
	for _, want := range []string{
		`"` + gate.Cookie + `=1; path=/; max-age=31536000; samesite=lax"`,
		`dataset.domain`,
		`"; domain=" + domain`,
		`"; secure"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("gate.js has no %s", want)
		}
	}
}
