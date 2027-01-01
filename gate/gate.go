// Package gate keeps the costly pages of a site for the clients that run
// scripts.
//
// A crawler with thousands of IPs passes every limit for each IP, but it
// runs no scripts. Wrap answers a gated request with a small page that sets
// Cookie and loads the URL again. A browser passes in one more request. The
// cookie is not a secret and it identifies nobody.
//
// A site gives the level of each request and puts the gate before its other
// middleware, so a stopped request costs almost nothing:
//
//	return gate.Wrap(ratelimit.Wrap(compress.Wrap(h, compress.Default)), gate.Config{
//		Title:  "KF Cards Gallery",
//		Task:   "see the cards",
//		Domain: "keyforge.cards",
//		Pass:   []string{client.CookieName},
//		Level:  level,
//	})
//
// Three kinds of client pass without the cookie:
//
//   - A request with a cookie of Config.Pass, such as a sign-in.
//   - A link preview bot (PreviewAgents), so a shared link keeps its preview.
//   - A search engine (SearchAgents), only on a ScriptsOrEngine request.
//
// The gate does not check the address of a client, so a crawler that takes
// the name of a bot passes.
//
// Redirect serves the same page on RedirectPath for an edge that stops the
// requests before the site. The script assets.Gate sets the cookie on each
// page of a site (layout.Site.Gate).
package gate

import (
	_ "embed"
	"html"
	"net/http"
	"strings"

	"github.com/dmikalova/mklv-ui/robots"
)

// Cookie is the name of the cookie that shows that the browser runs
// scripts. The gate page and assets.Gate set it to "1".
const Cookie = "mk_js"

// RedirectPath is where an edge sends a request that the gate would stop,
// with the URL of the request after a "#". The fragment never reaches a
// server, so the page is the same for everybody and the edge can keep it.
const RedirectPath = "/_gate"

// RedirectCacheControl is the cache lifetime of the page of Redirect.
const RedirectCacheControl = "public, max-age=3600, s-maxage=86400"

// PreviewAgents holds parts of the user agents of the link preview bots, in
// lower case.
var PreviewAgents = []string{
	"discordbot", "slackbot", "twitterbot", "facebookexternalhit", "telegrambot",
	"whatsapp", "linkedinbot", "redditbot", "mastodon", "bluesky", "skypeuripreview",
}

// SearchAgents holds parts of the user agents of the search engines, in
// lower case. They keep no cookie.
var SearchAgents = []string{
	"googlebot", "google-inspectiontool", "bingbot", "applebot", "duckduckbot",
	"yandexbot", "baiduspider", "seznambot", "mojeekbot", "qwantbot", "kagibot",
}

// Level tells which clients get a request.
type Level int

const (
	// Open is for every client.
	Open Level = iota
	// Scripts is for a client with the cookie, and for a link preview bot.
	Scripts
	// ScriptsOrEngine is Scripts, and a search engine also passes. Use it
	// for a page that must stay in a search index.
	ScriptsOrEngine
)

// Config is the gate of one site.
type Config struct {
	// Title is the title of the gate page, such as the name of the site.
	Title string
	// Task ends the two sentences of the gate page, such as "see the
	// cards": "Turn on JavaScript to see the cards."
	Task string
	// Domain is the parent domain of the cookie, such as "keyforge.cards".
	// Then every site of the domain shares one cookie. On another host,
	// such as localhost, the cookie is for that host only. It is optional.
	Domain string
	// Pass holds the names of other cookies that pass, such as the session
	// cookie of a sign-in.
	Pass []string
	// Level gives the level of a GET or HEAD request. Other methods pass.
	// Without it, every request passes.
	Level func(*http.Request) Level
}

//go:embed page.html
var pageHTML string

// Page returns the gate page of c. It sets the cookie and loads the URL
// again, or on RedirectPath it goes to the path after the "#".
func Page(c Config) []byte {
	task := c.Task
	if task == "" {
		task = "see the page"
	}

	text := strings.NewReplacer(
		"__TITLE__", html.EscapeString(c.Title),
		"__TASK__", html.EscapeString(task),
		"__DOMAIN__", html.EscapeString(c.Domain),
	).Replace(pageHTML)

	// The indent is most of the size of the page, and each stopped request
	// pays for it.
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}

	return []byte(strings.Join(lines, "\n"))
}

// Wrap returns next behind the gate of c. A stopped request gets 403 and
// the gate page, which no cache keeps and no index takes.
func Wrap(next http.Handler, c Config) http.Handler {
	page := Page(c)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !c.Stops(r) {
			next.ServeHTTP(w, r)

			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Robots-Tag", robots.TagNoIndex)
		w.WriteHeader(http.StatusForbidden)

		if r.Method != http.MethodHead {
			_, _ = w.Write(page)
		}
	})
}

// Redirect serves the gate page as a plain 200 that an edge can keep. Route
// it on RedirectPath.
func Redirect(c Config) http.Handler {
	page := Page(c)

	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", RedirectCacheControl)
		w.Header().Set("X-Robots-Tag", robots.TagNoIndex)
		_, _ = w.Write(page)
	})
}

// Stops reports whether the gate stops r.
func (c Config) Stops(r *http.Request) bool {
	if c.Level == nil || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
		return false
	}

	level := c.Level(r)
	if level == Open {
		return false
	}

	if hasCookie(r, Cookie) {
		return false
	}

	for _, name := range c.Pass {
		if hasCookie(r, name) {
			return false
		}
	}

	agent := strings.ToLower(r.UserAgent())
	if hasAny(agent, PreviewAgents) {
		return false
	}

	return level != ScriptsOrEngine || !hasAny(agent, SearchAgents)
}

func hasCookie(r *http.Request, name string) bool {
	c, err := r.Cookie(name)

	return err == nil && c.Value != ""
}

func hasAny(s string, parts []string) bool {
	for _, p := range parts {
		if strings.Contains(s, p) {
			return true
		}
	}

	return false
}
