package legal_test

import (
	"context"
	"io/fs"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/legal"
	"github.com/dmikalova/mklv-ui/static"
	"github.com/dmikalova/mklv-ui/theme"
)

// small is a config with only the facts that New needs.
func small() legal.Config {
	return legal.Config{
		Name:    "example.com",
		Changed: time.Date(2027, time.March, 4, 0, 0, 0, 0, time.UTC),
		Sites:   []string{"example.com"},
		Home:    layout.Link{URL: "/", Label: "All sites"},
		Email:   "support@example.com",
	}
}

// full is a config with every part.
func full() legal.Config {
	c := small()
	c.Sites = []string{"example.com", "Lists"}
	c.Intro = "One person runs them."
	c.Feedback = true
	c.ThemeCookie = "ex-theme"
	c.Cookies = []legal.Cookie{legal.GateCookie("Lists"), legal.TimeZoneCookie("Lists")}
	c.Storage = []legal.Item{{Name: "Lists:", Text: "the <order> in `list-order`."}}
	c.StorageNote = "Lists sends nothing."
	c.PageViews = "login.example.com"
	c.Server = []legal.Item{{Name: "Lists:", Text: "the totals."}}
	c.Companies = "Chat Inc. gets a notice."
	c.Sections = []legal.Section{{Title: "Extension", Body: templ.Raw("<p>It sends nothing.</p>")}}
	c.Terms = []legal.Section{{Title: "A fan project", Body: templ.Raw("<p>We are fans.</p>")}}
	c.Accounts = &legal.Accounts{
		Host:         "login.example.com",
		Page:         "https://example.com/account",
		CookiePrefix: "ex_",
		Avatar:       "round avatar",
		Role:         "editor",
		Shared:       "what you share on Lists",
		Items:        []legal.Item{{Text: "Your list settings."}},
		SiteData:     "your lists from Lists",
		Sections:     []legal.Section{{Title: "Lists", Body: templ.Raw("<p>Your lists.</p>")}},
	}

	return c
}

func site(t *testing.T) *layout.Site {
	t.Helper()

	b, err := theme.NewBundle(theme.Config{
		Cookie: theme.Cookie{Name: "ex-theme", Domain: "example.com"},
	})
	if err != nil {
		t.Fatal(err)
	}

	return &layout.Site{
		Name:  "Example",
		Title: "Example",
		Files: static.New(fstest.MapFS{}, static.Mount(assets.Prefix, assets.FS), b.Mount()),
		Theme: b,
	}
}

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

var (
	mainOf = regexp.MustCompile(`(?s)<main class="mk-legal">.*</main>`)
	tags   = regexp.MustCompile(`<[^>]*>`)
)

// pages renders both pages of a config and returns the HTML of their
// content, with single spaces.
func pages(t *testing.T, c legal.Config) (string, string) {
	t.Helper()

	d, err := legal.New(c)
	if err != nil {
		t.Fatal(err)
	}

	body := func(p templ.Component) string {
		return strings.Join(strings.Fields(mainOf.FindString(render(t, p))), " ")
	}

	s := site(t)

	return body(d.Privacy(s, layout.Page{})), body(d.Terms(s, layout.Page{}))
}

func plain(s string) string {
	return strings.Join(strings.Fields(tags.ReplaceAllString(s, "")), " ")
}

func has(t *testing.T, name, page string, want ...string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(page, w) {
			t.Errorf("%s has no %q", name, w)
		}
	}
}

func hasNot(t *testing.T, name, page string, bad ...string) {
	t.Helper()

	for _, b := range bad {
		if strings.Contains(page, b) {
			t.Errorf("%s has %q", name, b)
		}
	}
}

func TestBothPagesHaveTheDateTheContactAndTheLinks(t *testing.T) {
	privacy, terms := pages(t, full())
	for name, page := range map[string]string{"privacy": privacy, "terms": terms} {
		has(t, name, page,
			`<time datetime="2027-03-04">4 March 2027</time>`,
			`<a href="mailto:support@example.com">support@example.com</a>.`,
			`<a href="/privacy">Privacy</a>`,
			`<a href="/terms">Terms of use</a>`,
			`<a href="/">All sites</a>`,
			"Feedback item in the menu",
		)
	}
}

func TestPrivacyShowsEveryFact(t *testing.T) {
	page, _ := pages(t, full())

	has(t, "the privacy policy", page,
		"<code>ex-theme</code>, <code>ex-theme-mode</code>",
		"<code>mk_js</code>", "<code>tz</code>",
		"<code>ex_session</code>", "<code>ex_signed_in</code>", "<code>ex_refreshed</code>",
		"<code>ex_refresh</code>", "<code>ex_oauth</code>", "<code>ex_email</code>",
		"<code>mk-account</code>",
		"<strong>Lists:</strong> the &lt;order&gt; in <code>list-order</code>.",
		`<a href="https://example.com/account">account page</a>`,
		"<h3>Lists</h3><p>Your lists.</p>",
		"<h2>Extension</h2><p>It sends nothing.</p>",
	)
	has(t, "the privacy policy", plain(page),
		"covers every example.com site: example.com, Lists and the example.com accounts at "+
			"login.example.com. One person runs them.",
		"Only login.example.com reads it.",
		"The sites count page views without a cookie",
		"without the search terms, to login.example.com.",
		"Your user name and your round avatar.",
		"such as editor.",
		"except what you share on Lists.",
		"Your list settings.",
		"The download also has your lists from Lists, and the delete also deletes it.",
		"Lists sends nothing.",
		"Chat Inc. gets a notice. These companies",
	)
}

func TestTermsShowTheSectionsAndTheAccounts(t *testing.T) {
	_, page := pages(t, full())

	has(t, "the terms", page,
		"<h2>A fan project</h2><p>We are fans.</p>",
		"<h2>Accounts</h2>",
		`come "as is"`,
	)
	has(t, "the terms", plain(page),
		"apply to every example.com site and to the example.com accounts. If you",
		"the feedback form or other people",
		"We can close an account",
	)
}

// A part without a fact does not show, so a site never promises something
// about a feature that it does not have.
func TestAPartWithoutAFactDoesNotShow(t *testing.T) {
	privacy, terms := pages(t, small())

	has(t, "the privacy policy", plain(privacy),
		"covers every example.com site: example.com.",
		"The sites set no cookies.",
		"To ask a question or to report a problem, send an email to",
	)
	hasNot(t, "the privacy policy", privacy,
		"<table", "Data in your browser", "<h2>Accounts</h2>", "Page view", "page views",
		"Feedback", "mk-account", "pending deletes", "<strong></strong>", "<p></p>",
	)
	has(t, "the terms", plain(terms), "apply to every example.com site. If you")
	hasNot(t, "the terms", strings.ToLower(terms), "account", "feedback")
}

func TestNewNamesEachMissingFact(t *testing.T) {
	_, err := legal.New(legal.Config{Accounts: &legal.Accounts{}})
	if err == nil {
		t.Fatal("an empty config gives pages")
	}

	has(t, "the error", err.Error(),
		"Name", "Changed", "Sites", "Home", "Email",
		"Accounts.Host", "Accounts.Page", "Accounts.CookiePrefix")
}

// The pages do not change the lists of the config: a site can share them.
func TestTheConfigStaysTheSame(t *testing.T) {
	c := full()
	c.Sites = append(make([]string, 0, 8), c.Sites...)
	c.Storage = append(make([]legal.Item, 0, 8), c.Storage...)
	pages(t, c)

	if got := c.Sites[:3][2]; got != "" {
		t.Errorf("the spare place of Sites has %q", got)
	}

	if got := c.Storage[:2][1]; got != (legal.Item{}) {
		t.Errorf("the spare place of Storage has %v", got)
	}
}

func TestPageLinksTheStyleAndKeepsTheHead(t *testing.T) {
	page := render(t, legal.Page(site(t), layout.Page{Head: templ.Raw("<!--mine-->")}))
	head, _, _ := strings.Cut(page, "</head>")

	has(t, "the head", head, `<link rel="stylesheet" href="/static/`+assets.LegalCSS, "<!--mine-->")
}

// The frame is generic: no text of one family of sites is in the library.
func TestTheTextNamesNoFamily(t *testing.T) {
	privacy, terms := pages(t, full())

	css, err := fs.ReadFile(assets.FS, "css/legal.css")
	if err != nil {
		t.Fatal(err)
	}

	hasNot(t, "the package", strings.ToLower(privacy+terms+string(css)),
		"keyforge", "mklv.tech", "kf-", "kf_", "mklv_")
}

// TestElsewhere checks that both pages tell when an account is shared with
// another family of sites, and only then.
func TestElsewhere(t *testing.T) {
	for _, shared := range []bool{true, false} {
		c := full()
		c.Accounts.Elsewhere = shared
		privacy, terms := pages(t, c)

		if strings.Contains(privacy, "also works on other sites") != shared ||
			strings.Contains(terms, "also deletes it on the other sites") != shared {
			t.Errorf("shared %v: the pages do not agree", shared)
		}
	}
}

// TestEcosystem checks that the policy links the group that shares the
// account.
func TestEcosystem(t *testing.T) {
	c := full()
	c.Accounts.Ecosystem = layout.Link{URL: "https://example.org", Label: "example.org"}
	privacy, terms := pages(t, c)

	has(t, "privacy", privacy, `<a href="https://example.org">example.org</a>`)
	has(t, "terms", terms, "also deletes it on the other sites")
}

// TestMoreLinks checks the order of the links at the end of both pages.
func TestMoreLinks(t *testing.T) {
	c := full()
	c.Links = []layout.Link{{URL: "/credits", Label: "Credits"}}
	privacy, terms := pages(t, c)

	const want = "Privacy Terms of use Credits All sites"
	for name, page := range map[string]string{"privacy": privacy, "terms": terms} {
		if got := plain(page); !strings.HasSuffix(got, want) {
			t.Errorf("%s ends with %q", name, got[max(0, len(got)-60):])
		}
	}
}
