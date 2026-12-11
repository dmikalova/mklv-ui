package layout

import (
	"context"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// notFoundKey marks the context of a request that NotFoundView serves.
type notFoundKey struct{}

// maxLoggedPath bounds the path in the log line of a 404.
const maxLoggedPath = 200

// NotFoundView serves view as the 404 page: the main view of the site, with
// a small "Page not found" notice at the top. The URL stays the path that
// the reader asked for. There is no redirect. Route the paths that no other
// route takes to it, with the home page as the view:
//
//	mux.Handle("GET /", layout.NotFoundView(home))
//
// A view that writes 200 sends 404 in its place, with Cache-Control
// no-store and no validators. Another status, such as a 500, stays. Shell
// adds the notice, the title "Page not found", a noindex robots tag and no
// canonical link. views.js (assets.Views) marks the page view as a 404. The
// handler writes one log line for each 404. A GET pattern also takes HEAD
// requests.
func NotFoundView(view http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		slog.InfoContext(r.Context(), "page not found", "status", http.StatusNotFound,
			"path", truncate(r.URL.Path, maxLoggedPath))

		r = r.Clone(context.WithValue(r.Context(), notFoundKey{}, true))
		// The view must not answer 304 for the page of another path.
		r.Header.Del("If-None-Match")
		r.Header.Del("If-Modified-Since")

		view.ServeHTTP(&notFoundWriter{ResponseWriter: w}, r)
	})
}

// IsNotFound reports whether NotFoundView serves the request of ctx. A view
// can use it to leave out work that a 404 does not need, such as a count of
// the search errors.
func IsNotFound(ctx context.Context) bool {
	v, _ := ctx.Value(notFoundKey{}).(bool)
	return v
}

// notFoundWriter sends 404 in place of 200.
type notFoundWriter struct {
	http.ResponseWriter

	wrote bool
}

func (w *notFoundWriter) WriteHeader(code int) {
	if w.wrote {
		return
	}

	w.wrote = true

	if code == http.StatusOK {
		code = http.StatusNotFound
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Del("ETag")
		h.Del("Last-Modified")
	}

	w.ResponseWriter.WriteHeader(code)
}

func (w *notFoundWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}

	return w.ResponseWriter.Write(b)
}

// Flush lets a view stream its page.
func (w *notFoundWriter) Flush() {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}

	_ = http.NewResponseController(w.ResponseWriter).Flush()
}

// Unwrap gives http.ResponseController the writer below.
func (w *notFoundWriter) Unwrap() http.ResponseWriter { return w.ResponseWriter }

// fileExt matches a path that ends in a file extension.
var fileExt = regexp.MustCompile(`\.[A-Za-z0-9]{1,5}$`)

// The bounds of PathWords.
const (
	maxPathWords     = 8
	maxPathWordRunes = 80
)

// PathWords returns the words of a path for the search field of a 404
// page, such as "some typo name" for "some-typo-name". A word is a run of
// letters and digits. Each other character splits the words. It keeps at
// most 8 words and 80 characters, in lower case. Give it the part of the
// path that can hold a name: leave out a route prefix, such as "/d/".
//
// A path that ends in a file extension, such as "/wp-login.php", gives no
// words: it asks for a file, not a name, and a search for it costs work
// for nothing. The words are plain text. A template escapes them as any
// other value.
func PathWords(path string) string {
	if fileExt.MatchString(path) {
		return ""
	}

	words := strings.FieldsFunc(strings.ToLower(path), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})

	var b strings.Builder

	for i, w := range words {
		if i == maxPathWords {
			break
		}

		n := utf8.RuneCountInString(b.String())
		if i > 0 {
			n++
		}

		if n+utf8.RuneCountInString(w) > maxPathWordRunes {
			break
		}

		if i > 0 {
			b.WriteByte(' ')
		}

		b.WriteString(w)
	}

	return b.String()
}

// truncate cuts s to at most n bytes, on a rune boundary.
func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	for n > 0 && !utf8.RuneStart(s[n]) {
		n--
	}

	return s[:n]
}
