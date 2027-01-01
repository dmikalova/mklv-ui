package layout_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/assets"
	"github.com/dmikalova/mklv-ui/icons"
	"github.com/dmikalova/mklv-ui/lang"
	"github.com/dmikalova/mklv-ui/layout"
	"github.com/dmikalova/mklv-ui/static"
	"github.com/dmikalova/mklv-ui/theme"
)

const mark = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <rect width="32" height="32" rx="7" fill="{{primary-container}}" />
  <path d="M4 4h8" stroke="{{on-primary-container}}" />
</svg>`

func testSite(t *testing.T) *layout.Site {
	t.Helper()

	b, err := theme.NewBundle(theme.Config{
		Default: "default",
		Mode:    theme.System,
		Variant: theme.Fidelity,
		Cookie:  theme.Cookie{Name: "kf-theme", Domain: "keyforge.cards"},
		Themes: []theme.Spec{
			{Name: "default", Label: "Default", Seed: "#f5a623", Neutral: "#2b1d33"},
			{Name: "untamed", Label: "Untamed", Seed: "#b4472c", Secondary: "#33805b"},
		},
		Favicon: mark,
	})
	if err != nil {
		t.Fatal(err)
	}

	site := fstest.MapFS{"css/app.css": {Data: []byte("body{}")}}

	return &layout.Site{
		Name:        "Cards",
		Title:       "KeyForge card gallery",
		Description: "Search every KeyForge card.",
		Origin:      "https://gallery.keyforge.cards",
		SiteName:    "keyforge.cards",
		Parent:      layout.Link{URL: "https://keyforge.cards", Label: "keyforge.cards"},
		Logo: layout.Image{
			Src:    "https://example.com/logo.webp",
			Alt:    "KeyForge",
			Width:  82,
			Height: 40,
		},
		Files:    static.New(site, static.Mount(assets.Prefix, assets.FS), b.Mount()),
		Theme:    b,
		Manifest: "/manifest.webmanifest",
		Styles:   []string{"css/app.css"},
		Datastar: true,
		Feedback: true,
		About: layout.About{
			Credits: []layout.Credit{
				{Text: "Card data: Master Vault", URL: "https://www.keyforgegame.com"},
			},
			Privacy: layout.Privacy{
				Cookies: []layout.Entry{
					{Name: "kf-theme", Purpose: "the theme", Lifetime: "1 year"},
				},
				Storage:   []layout.Entry{{Name: "kfsearch.size", Purpose: "the card size"}},
				Statement: "This site does not track you.",
			},
			Disclaimer: "Unofficial fan site.",
			Source:     layout.Link{URL: "https://github.com/dmikalova/keyforge-gallery"},
		},
		Help:      layout.Help{Title: "Search examples", Src: "/syntax/content", Page: "/syntax"},
		Search:    true,
		Random:    true,
		Shortcuts: []layout.Shortcut{{Keys: "+ / -", Text: "Change the card size"}},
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

func contains(t *testing.T, html string, want ...string) {
	t.Helper()

	for _, w := range want {
		if !strings.Contains(html, w) {
			t.Errorf("page has no %s", w)
		}
	}
}

func testPage() layout.Page {
	return layout.Page{
		Title:  "Search examples",
		Path:   "/syntax",
		OG:     layout.OG{Image: "https://gallery.keyforge.cards/og.jpg"},
		Body:   templ.Attributes{"data-signals": `{"q":""}`},
		Middle: templ.Raw(`<form id="bar"><input data-mk-search></form>`),
		Wide:   true,
		Actions: []layout.Action{{
			ID: "random", Label: "Random card", Icon: icons.Random(),
			Href: "/random", Attrs: templ.Attributes{"data-mk-random": true, "rel": "nofollow"},
		}},
		Feedback: templ.Attributes{"data-date": "2026-12-03"},
	}
}

func TestShellHead(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	html := render(t, layout.Shell(s, testPage()))

	contains(
		t,
		html,
		"<!doctype html>",
		`<html lang="en">`,
		"<title>Search examples · KeyForge card gallery</title>",
		`<link rel="canonical" href="https://gallery.keyforge.cards/syntax">`,
		`<meta property="og:title" content="Search examples">`,
		`<meta property="og:image" content="https://gallery.keyforge.cards/og.jpg">`,
		`<meta property="og:site_name" content="keyforge.cards">`,
		`<meta name="twitter:card" content="summary_large_image">`,
		`media="(prefers-color-scheme: light)"`,
		`<link rel="manifest" href="/manifest.webmanifest" crossorigin="use-credentials">`,
		`<link rel="icon" type="image/svg+xml" href="/static/mklv-theme/favicon/default-dark.svg?v=`,
		`<script src="/static/mklv-ui/js/ui.js?v=`,
		`<script src="/static/mklv-ui/js/feedback.js?v=`,
		`<script type="module" src="/static/mklv-ui/js/datastar.min.js?v=`,
		`data-signals="{&#34;q&#34;:&#34;&#34;}"`,
	)

	// The theme script, the theme CSS, ui.css and the site CSS are in the page,
	// so the first paint needs no more requests.
	for _, name := range []string{theme.ScriptFile, theme.CSSFile, assets.UICSS, "css/app.css"} {
		if strings.Contains(html, s.Files.Asset(name)) {
			t.Errorf("the page links %s", name)
		}
	}

	contains(t, html, "<style>body{}</style>", `--primary:`, `.mk-header`)

	// The theme script runs in the head before the first paint.
	if !strings.Contains(html, "globalThis.mklvTheme") {
		t.Error("the theme script is not in the page")
	}

	if strings.Contains(html, "mklvTZ") {
		t.Error("a site without TZ loads tz.js")
	}

	// Discord shows the alt text over the preview image.
	if strings.Contains(html, "image:alt") {
		t.Error("the page has an image alt text for the link preview")
	}
}

// TestShellPreconnect checks the preconnect link of an image origin.
func TestShellHasNoFooter(t *testing.T) {
	html := render(t, layout.Shell(testSite(t), testPage()))
	if strings.Contains(html, "<footer") {
		t.Error("the shell has a footer: put the links in the About dialog")
	}
}

func TestShellPreconnect(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Preconnect = []string{"https://storage.googleapis.com"}
	contains(
		t,
		render(t, layout.Shell(s, testPage())),
		`<link rel="preconnect" href="https://storage.googleapis.com">`,
	)
}

func TestShellTZ(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.TZ = true
	s.TZDomain = "keyforge.cards"
	s.Scripts = []string{"css/app.css"}
	html := render(t, layout.Shell(s, testPage()))

	tz := `<script data-domain="keyforge.cards">`
	contains(t, html, tz, "globalThis.mklvTZ")

	// tz.js runs before the deferred scripts of the site, not deferred.
	if i, j := strings.Index(html, tz), strings.Index(html, `src="/static/css/app.css`); i > j {
		t.Error("tz.js comes after the site scripts")
	}

	s.TZDomain = ""
	contains(t, render(t, layout.Shell(s, testPage())), "<script>// The tz cookie")
}

func TestShellGate(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	gate := `src="/static/` + assets.Gate

	if html := render(t, layout.Shell(s, testPage())); strings.Contains(html, gate) {
		t.Error("a site without the gate loads gate.js")
	}

	s.Gate = true
	s.GateDomain = "keyforge.cards"
	s.Scripts = []string{"css/app.css"}
	html := render(t, layout.Shell(s, testPage()))

	contains(t, html, gate, `data-domain="keyforge.cards" defer></script>`)

	if i, j := strings.Index(html, gate), strings.Index(html, `src="/static/css/app.css`); i > j {
		t.Error("gate.js comes after the site scripts")
	}
}

func TestHeader(t *testing.T) {
	t.Parallel()

	html := render(t, layout.Header(testSite(t), testPage()))

	contains(
		t,
		html,
		`<header id="mk-header" class="mk-header">`,
		`<a class="mk-mark" href="https://keyforge.cards"`,
		`fill="var(--primary-container)"`,
		`<a class="mk-brand" href="/">`,
		`<img class="mk-logo" src="https://example.com/logo.webp" alt="KeyForge" width="82" height="40">`,
		`<span class="mk-name">Cards</span>`,
		`<div class="mk-middle mk-wide">`,
		`<a id="random" class="mk-icon-btn" title="Random card" aria-label="Random card" href="/random"`,
		`popovertarget="mk-menu"`,
		`<div id="mk-menu" class="mk-menu" popover`,
	)

	// A header action shows in the header on every screen, so the menu has
	// no copy of it.
	if n := strings.Count(html, `href="/random"`); n != 1 {
		t.Errorf("the random action shows %d times, want 1", n)
	}

	// The menu order: Feedback, About, Theme, then the help.
	order := []string{`data-mk-open="mk-feedback"`, `data-mk-open="mk-about"`,
		`data-mk-open="mk-theme"`, `data-mk-open="mk-help"`}
	at := 0

	for _, o := range order {
		i := strings.Index(html[at:], o)
		if i < 0 {
			t.Fatalf("menu item %s is missing or out of order", o)
		}

		at += i
	}

	if !strings.Contains(html, "<span>Search examples</span>") {
		t.Error("the help item does not have the help title")
	}
}

func TestHeaderLogoText(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Logo = layout.Image{}
	s.LogoText = "KeyForge"
	html := render(t, layout.Header(s, layout.Page{}))
	contains(
		t,
		html,
		`<a class="mk-brand" href="/"><span class="mk-logo-text">KeyForge</span> <svg class="mk-icon mk-brand-sep"`,
	)
	contains(
		t,
		html,
		`<path d="m9 18 6-6-6-6"></path></svg> <span class="mk-name">Cards</span></a>`,
	)

	if strings.Contains(html, "<img") {
		t.Error("a text logo has an image")
	}

	// A site whose name is its text logo shows the name once.
	s.Name = "KeyForge"
	html = render(t, layout.Header(s, layout.Page{}))
	if strings.Contains(html, "mk-logo-text") || strings.Contains(html, "mk-brand-sep") {
		t.Error("the header shows the text logo and the same name")
	}
}

func TestHeaderCrumb(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Logo = layout.Image{}
	s.LogoText = "KeyForge"
	html := render(t, layout.Header(s, layout.Page{Crumb: "Rulings Manager"}))
	contains(
		t,
		html,
		`<span class="mk-name">Cards</span> <svg class="mk-icon mk-brand-sep mk-crumb-sep"`,
	)
	contains(t, html, `<span class="mk-name mk-crumb">Rulings Manager</span></a>`)

	if strings.Contains(render(t, layout.Header(s, layout.Page{})), "mk-crumb") {
		t.Error("a page without a crumb has one")
	}
}

func TestHeaderLogoOutline(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Logo.Outline = true
	contains(t, render(t, layout.Header(s, layout.Page{})),
		`<img class="mk-logo mk-logo-outline" src="https://example.com/logo.webp"`)
}

func TestShellHeadingFont(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Files = static.New(
		fstest.MapFS{"font/h.woff": {Data: []byte("woff")}},
		static.Mount(assets.Prefix, assets.FS),
		s.Theme.Mount(),
	)
	s.HeadingFont = &layout.HeadingFont{
		Family:  `Teu"ton`,
		File:    layout.Font{Name: "font/h.woff", Type: "font/woff"},
		Preload: true,
	}
	url := s.Files.Asset("font/h.woff")
	html := render(t, layout.Shell(s, layout.Page{}))

	contains(t, html,
		`<link rel="preload" href="`+url+`" as="font" type="font/woff" crossorigin>`,
		`<style>@font-face{font-family:"Teu\22 ton";src:url("`+url+`") format("woff");`+
			`font-weight:400;font-style:normal;font-display:swap}`+
			`:root{--mk-font-heading:"Teu\22 ton",serif;--mk-font-heading-weight:400}</style>`,
	)

	// The custom properties are set before ui.css uses them.
	if strings.Index(html, "<style>@font-face") > strings.Index(html, ".mk-header") {
		t.Error("the heading font comes after ui.css")
	}

	s.HeadingFont.Preload = false
	if strings.Contains(render(t, layout.Shell(s, layout.Page{})), `rel="preload"`) {
		t.Error("the heading font has a preload without Preload")
	}

	s.HeadingFont = nil
	if strings.Contains(render(t, layout.Shell(s, layout.Page{})), "@font-face") {
		t.Error("a site without a heading font has a font-face rule")
	}
}

func TestShellTZDay(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.TZ = true
	s.TZDomain = "keyforge.cards"
	html := render(t, layout.Shell(s, layout.Page{TZDay: "2026-12-03"}))

	tz := `<script data-day="2026-12-03" data-domain="keyforge.cards">// The tz cookie`
	contains(t, html, tz)

	// tz.js runs before the style sheets, so a reload comes early.
	if strings.Index(html, tz) > strings.Index(html, "<style>") {
		t.Error("tz.js comes after a style sheet")
	}
}

func TestHeaderWithoutMiddle(t *testing.T) {
	t.Parallel()

	html := render(t, layout.Header(testSite(t), layout.Page{}))
	contains(t, html, `<div class="mk-spacer"></div>`)

	if strings.Contains(html, "mk-actions") || strings.Contains(html, "mk-page-items") {
		t.Error("a page without actions has an actions bar")
	}
}

func TestDialogs(t *testing.T) {
	t.Parallel()

	html := render(t, layout.Dialogs(testSite(t), testPage()))

	contains(
		t,
		html,
		// Theme
		`<dialog id="mk-theme" class="mk-dialog mk-theme-dialog"`,
		`value="dark" data-mk-mode`,
		`value="light" data-mk-mode`,
		`value="system" data-mk-mode`,
		`data-mk-tile="untamed" data-theme="untamed" data-mode="dark"`,
		`<span class="mk-tile-name">Untamed</span>`,
		// About
		`<h2 id="mk-about-title">About Cards</h2>`,
		`<a href="https://www.keyforgegame.com" rel="noopener">Card data: Master Vault</a>`,
		`<code>kf-theme</code>: the theme (1 year)`,
		`<code>kfsearch.size</code>:`,
		"This site does not track you.",
		`<p class="mk-disclaimer">Unofficial fan site.</p>`,
		`<a class="mk-about-link" href="https://github.com/dmikalova/keyforge-gallery" rel="noopener">`,
		`<span>Source code</span>`,
		// Help
		`<h2 id="mk-help-title">Search examples</h2>`,
		`data-mk-src="/syntax/content"`,
		`<a class="mk-icon-btn mk-dialog-page" href="/syntax" aria-label="Open Search examples as a page"`,
		`<table class="mk-keys">`,
		"<kbd>/</kbd>",
		"<kbd>?</kbd>",
		"<kbd>r</kbd>",
		"<kbd>t</kbd>",
		"<kbd>Esc</kbd>",
		"<kbd>+ / -</kbd>",
		// Feedback
		`<form id="feedback-form" class="mk-dialog-form" data-date="2026-12-03">`,
		`id="feedback-text"`,
		`name="website"`,
		`id="feedback-status"`,
	)
}

func TestDialogsWithoutFeedback(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Feedback = false
	s.Random = false
	html := render(t, layout.Shell(s, layout.Page{}))

	for _, no := range []string{`id="mk-feedback"`, "feedback.js", "<kbd>r</kbd>"} {
		if strings.Contains(html, no) {
			t.Errorf("page has %s", no)
		}
	}
}

func TestAssetsExist(t *testing.T) {
	t.Parallel()

	files := static.New(nil, static.Mount(assets.Prefix, assets.FS))
	for _, name := range []string{
		assets.UI, assets.UICSS, assets.Calendar, assets.Datastar, assets.Feedback, assets.TZ, assets.Gate,
	} {
		if !files.HasAsset(name) {
			t.Errorf("no asset %s", name)
		}
	}
}

func day(s string) time.Time {
	t, err := time.Parse(layout.DateLayout, s)
	if err != nil {
		panic(err)
	}

	return t
}

func hooks() layout.CalendarHooks {
	return layout.CalendarHooks{
		First:  day("2026-11-10"),
		Last:   day("2026-12-03"),
		DayURL: func(d time.Time) string { return "/d/" + d.Format(layout.DateLayout) },
		MonthURL: func(y int, m time.Month, _ time.Time) string {
			return "/calendar?month=" + layout.MonthParam(y, m)
		},
	}
}

func TestCalendar(t *testing.T) {
	t.Parallel()

	c := layout.NewCalendar(2026, time.December, day("2026-12-02"), day("2026-12-03"), hooks())

	if c.Prev != "/calendar?month=2026-11" || c.Next != "" {
		t.Errorf("prev %q next %q", c.Prev, c.Next)
	}

	// December 2026 starts on a Tuesday and has five rows.
	if len(c.Weeks) != 5 || !c.Weeks[0][0].Blank || !c.Weeks[0][1].Blank || c.Weeks[0][2].Blank {
		t.Errorf("weeks %+v", c.Weeks[0])
	}

	d3 := c.Weeks[0][4]
	if d3.ID() != "2026-12-03" || d3.Disabled || d3.URL != "/d/2026-12-03" {
		t.Errorf("Dec 3 = %+v", d3)
	}

	d4 := c.Weeks[0][5]
	if !d4.Disabled || d4.URL != "" {
		t.Errorf("Dec 4 is after the last day: %+v", d4)
	}

	html := render(t, layout.CalendarMonth(c))
	contains(t, html,
		`<span class="mk-cal-title">December 2026</span>`,
		`<a class="mk-day mk-today" href="/d/2026-12-03" data-mk-day="2026-12-03">3</a>`,
		`<a class="mk-day mk-selected" href="/d/2026-12-02" data-mk-day="2026-12-02">2</a>`,
		`<span class="mk-day mk-off">4</span>`,
		`data-mk-cal-month="/calendar?month=2026-11"`,
	)
}

func TestCalendarWeekStartAndSpan(t *testing.T) {
	t.Parallel()

	h := hooks()
	h.WeekStart = time.Monday
	h.Span = 7

	// The week from Monday Nov 30 to Sunday Dec 6.
	c := layout.NewCalendar(2026, time.December, day("2026-11-30"), day("2026-12-03"), h)

	// December 2026 starts on a Tuesday: one blank cell from Monday.
	if !c.Weeks[0][0].Blank || c.Weeks[0][1].ID() != "2026-12-01" {
		t.Errorf("first row %+v", c.Weeks[0])
	}

	// The 31st is a Thursday: column 3 of the last row.
	last := c.Weeks[len(c.Weeks)-1]
	if last[3].ID() != "2026-12-31" || !last[4].Blank {
		t.Errorf("last row %+v", last)
	}

	html := render(t, layout.CalendarMonth(c))
	contains(
		t,
		html,
		`<div class="mk-cal-grid"><span class="mk-cal-label" aria-hidden="true">M</span>`,
		`<a class="mk-day mk-selected" href="/d/2026-12-01" data-mk-day="2026-12-01">1</a>`,
		`<a class="mk-day mk-selected mk-today" href="/d/2026-12-03"`,
		`<span class="mk-day mk-selected mk-off">6</span>`,
	)

	if strings.Contains(html, `mk-selected mk-off">7<`) {
		t.Error("the span marks the day after the week")
	}
}

func TestCalendarClampsTheMonth(t *testing.T) {
	t.Parallel()

	c := layout.NewCalendar(2025, time.March, time.Time{}, day("2026-12-03"), hooks())
	if c.Year != 2026 || c.Month != time.November || c.Prev != "" || c.Next == "" {
		t.Errorf("got %d-%d prev %q next %q", c.Year, c.Month, c.Prev, c.Next)
	}

	if !c.Weeks[1][1].Disabled { // Nov 9 is before the first day.
		t.Errorf("Nov 9 = %+v", c.Weeks[1][1])
	}

	if layout.CalendarFor(time.Time{}, day("2026-12-03"), hooks()).Month != time.December {
		t.Error("CalendarFor without a day is not the month of today")
	}
}

func TestMonthHandler(t *testing.T) {
	t.Parallel()

	h := layout.MonthHandler(
		func(*http.Request) layout.CalendarHooks { return hooks() },
		func(*http.Request) time.Time { return day("2026-12-03") },
	)

	rec := httptest.NewRecorder()
	h.ServeHTTP(
		rec,
		httptest.NewRequest(http.MethodGet, "/calendar?month=2026-11&day=2026-11-20", nil),
	)
	contains(
		t,
		rec.Body.String(),
		"November 2026",
		`class="mk-day mk-selected" href="/d/2026-11-20"`,
	)

	for _, q := range []string{"month=nope", "month=2026-11&day=x"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/calendar?"+q, nil))

		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status %d", q, rec.Code)
		}
	}
}

func TestDateNav(t *testing.T) {
	t.Parallel()

	n := layout.DateNav{
		Label:    "Dec 3, 2026",
		Prev:     "/d/2026-12-02",
		Today:    "/",
		IsToday:  true,
		Random:   "/random",
		Calendar: layout.CalendarFor(day("2026-12-03"), day("2026-12-03"), hooks()),
	}

	html := render(t, layout.DateNavBar(n))
	contains(t, html,
		`<a class="mk-icon-btn mk-prev" href="/d/2026-12-02"`,
		`<button type="button" class="mk-icon-btn mk-next" disabled`,
		`<button type="button" class="mk-datenav-today" disabled`,
		`popovertarget="mk-calendar-pop"`,
		`<div id="mk-calendar-pop" class="mk-calendar-pop" popover>`,
		`data-mk-random`,
	)

	n.IsToday = false
	contains(t, render(t, layout.DateNavBar(n)), `<a class="mk-datenav-today" href="/"`)

	if strings.Contains(html, "mk-cal-legend") {
		t.Error("a date nav without a legend has one")
	}

	contains(t, html, `aria-label="Random" title="Random (r)"`, `<span>Today</span>`)
}

func TestDateNavLabels(t *testing.T) {
	t.Parallel()

	n := layout.DateNav{
		Label:       "Week 48",
		Today:       "/",
		TodayLabel:  "This week",
		Random:      "/random",
		RandomLabel: "Random week",
		Calendar:    layout.CalendarFor(day("2026-12-03"), day("2026-12-03"), hooks()),
		Legend:      []layout.Legend{{Status: "won", Label: "Bingo"}},
	}

	contains(
		t,
		render(t, layout.DateNavBar(n)),
		`<a class="mk-datenav-today" href="/" aria-label="This week">`,
		`<span>This week</span>`,
		`aria-label="Random week" title="Random week (r)"`,
		`<p class="mk-cal-legend"><span><i class="mk-swatch" data-status="won" aria-hidden="true"></i>Bingo</span>`,
	)
}

// TestShellInlineURLs checks that a relative url() of an inline style sheet
// points at the versioned file, and that the others stay.
func TestShellInlineURLs(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Files = static.New(
		fstest.MapFS{
			"css/app.css": {Data: []byte(`a{background:url("../img/a.svg")}` +
				`b{background:url(https://x.test/b.png)}c{background:url('/d.png')}` +
				`d{content:"</style>"}`)},
			"img/a.svg": {Data: []byte("<svg></svg>")},
		},
		static.Mount(assets.Prefix, assets.FS),
		s.Theme.Mount(),
	)
	html := render(t, layout.Shell(s, layout.Page{}))

	contains(t, html,
		`a{background:url("`+s.Files.Asset("img/a.svg")+`")}`,
		`b{background:url(https://x.test/b.png)}`,
		`c{background:url('/d.png')}`,
		`d{content:"\3c /style>"}`,
	)
}

// TestShellEmojiAfterLoad checks that the emoji font rules are not in the
// page, and that a script adds them after the load event.
func TestShellEmojiAfterLoad(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	if strings.Contains(render(t, layout.Shell(s, layout.Page{})), "emoji.css") {
		t.Error("a site without the emoji font loads emoji.css")
	}

	b, err := theme.NewBundle(theme.Config{
		Default:  "default",
		Mode:     theme.System,
		Variant:  theme.Fidelity,
		Cookie:   theme.Cookie{Name: "kf-theme"},
		Themes:   []theme.Spec{{Name: "default", Label: "Default", Seed: "#f5a623"}},
		EmojiURL: "https://example.com/emoji/v50/",
	})
	if err != nil {
		t.Fatal(err)
	}

	s.Theme = b
	s.Files = static.New(fstest.MapFS{}, static.Mount(assets.Prefix, assets.FS), b.Mount())
	html := render(t, layout.Shell(s, layout.Page{}))
	href := s.Files.Asset(theme.EmojiCSSFile)

	contains(t, html,
		`<script>addEventListener("load",()=>{`,
		`l.href="`+href+`"`,
		`<noscript><link rel="stylesheet" href="`+href+`"></noscript>`,
	)

	if strings.Contains(html, "@font-face {\n  font-family: \"Noto Color Emoji") {
		t.Error("the emoji font rules are in the page")
	}

	css, ok := s.Files.Bytes(theme.EmojiCSSFile)
	if !ok || !bytes.Contains(css, []byte(`font-family: "Noto Color Emoji"`)) {
		t.Error("emoji.css has no emoji font rules")
	}
}

// TestLanguage checks the Language item, its dialog, the lang attribute and
// the hreflang links.
func TestLanguage(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Language = &lang.Setting{
		Languages: []lang.Language{{Code: "en"}, {Code: "de", Note: "90% of the cards"}},
		Cookie:    "kf-lang",
		Domain:    "keyforge.cards",
	}
	p := testPage()
	p.Lang = "de"
	p.Alternates = []layout.Alternate{
		{Lang: "en", URL: "https://gallery.keyforge.cards/syntax"},
		{Lang: "de", URL: "https://gallery.keyforge.cards/syntax?lang=de"},
		{Lang: "x-default", URL: "https://gallery.keyforge.cards/syntax"},
	}
	html := render(t, layout.Shell(s, p))

	contains(
		t,
		html,
		`<html lang="de"`,
		`<link rel="alternate" hreflang="de" href="https://gallery.keyforge.cards/syntax?lang=de">`,
		`<link rel="alternate" hreflang="x-default" href="https://gallery.keyforge.cards/syntax">`,
		`data-mk-open="mk-lang"`,
		`<span class="mk-item-value">de</span>`,
		`<dialog id="mk-lang" class="mk-dialog mk-lang-dialog" aria-labelledby="mk-lang-title" data-mk-cookie="kf-lang" data-mk-default="en" data-mk-domain="keyforge.cards" data-mk-param="lang">`,
		`data-mk-lang="en" aria-pressed="false"><span class="mk-lang-name">English</span>`,
		`data-mk-lang="de" aria-pressed="true"><span class="mk-lang-name">Deutsch</span> <span class="mk-lang-note">90% of the cards</span>`,
	)

	// One language: no item and no dialog.
	s.Language.Languages = s.Language.Languages[:1]
	html = render(t, layout.Shell(s, testPage()))

	for _, no := range []string{`id="mk-lang"`, `data-mk-open="mk-lang"`, `hreflang`} {
		if strings.Contains(html, no) {
			t.Errorf("page with one language has %s", no)
		}
	}

	contains(t, html, `<html lang="en"`)
}

// TestShellNoDescription checks that a page with NoDescription has no
// description, not even the site description.
func TestShellNoDescription(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Description = "The site description."
	p := testPage()
	p.Description = "The page description."

	contains(
		t,
		render(t, layout.Shell(s, p)),
		`<meta name="description" content="The page description.">`,
	)

	p.NoDescription = true
	html := render(t, layout.Shell(s, p))

	for _, tag := range []string{`name="description"`, `og:description`, `twitter:description`} {
		if strings.Contains(html, tag) {
			t.Errorf("a page without a description has %s", tag)
		}
	}
}

func TestHelpBeside(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Help.Beside = true
	html := render(t, layout.Shell(s, layout.Page{Middle: templ.Raw(`<form id="bar"></form>`)}))

	contains(t, html,
		`<nav class="mk-actions" aria-label="Page actions">`,
		`class="mk-icon-btn mk-help-btn" data-mk-open="mk-help"`,
		`class="mk-item mk-beside-item" role="menuitem" data-mk-open="mk-help"`,
		`aria-labelledby="mk-help-title" data-mk-beside>`,
	)

	html = render(t, layout.Shell(testSite(t), layout.Page{}))
	for _, no := range []string{`class="mk-icon-btn mk-help-btn"`, `mk-item mk-beside-item`, `data-mk-beside>`} {
		if strings.Contains(html, no) {
			t.Errorf("a modal help has %s", no)
		}
	}
}

func TestActionMenuOnly(t *testing.T) {
	t.Parallel()

	p := testPage()
	p.Actions = append(p.Actions, layout.Action{
		ID: "dl", ItemID: "dl-item", Label: "Download JSON", Icon: icons.Random(),
		Href: "/dl", MenuOnly: true,
	})
	html := render(t, layout.Shell(testSite(t), p))

	if strings.Contains(html, `id="dl" class="mk-icon-btn"`) {
		t.Error("a menu-only action has a header icon")
	}

	_, menu, ok := strings.Cut(html, `id="mk-menu"`)
	if !ok {
		t.Fatal("no menu")
	}

	contains(t, menu, `id="dl-item" class="mk-item mk-page-item"`)
}

// An action with Text shows its label beside the icon in the header, and
// the label names it, so it needs no aria-label.
func TestActionText(t *testing.T) {
	t.Parallel()

	p := testPage()
	p.Actions = append(p.Actions, layout.Action{
		ID: "manage", Label: "Manage", Icon: icons.Random(), Href: "/manage", Text: true,
	})
	html := render(t, layout.Shell(testSite(t), p))

	_, head, ok := strings.Cut(html, `id="manage"`)
	if !ok {
		t.Fatal("no header action")
	}

	head, _, _ = strings.Cut(head, "</a>")
	contains(t, head, `class="mk-icon-btn mk-text-btn"`)
	contains(t, head, `<span>Manage</span>`)

	if strings.Contains(head, "aria-label") {
		t.Error("an action with its text has an aria-label")
	}
}

// A site without a help text has no Help item and no Help dialog. A page
// with its own help gets both.
func TestNoHelp(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Help = layout.Help{}
	html := render(t, layout.Shell(s, layout.Page{}))

	for _, no := range []string{`id="mk-help"`, `data-mk-open="mk-help"`} {
		if strings.Contains(html, no) {
			t.Errorf("a site without help has %s", no)
		}
	}

	html = render(t, layout.Shell(s, layout.Page{Help: &layout.Help{Src: "/rules"}}))
	for _, want := range []string{`id="mk-help"`, `data-mk-open="mk-help"`} {
		if !strings.Contains(html, want) {
			t.Errorf("a page with help has no %s", want)
		}
	}
}

// TestHelpKeys checks that keys that do the same show in their own boxes,
// and that a help text with its own keys gets no Keys section.
func TestHelpKeys(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Shortcuts = []layout.Shortcut{{Keys: "Tab, Enter", Text: "Take the suggestion"}}

	html := render(t, layout.Dialogs(s, testPage()))
	contains(t, html, "<h3>Keys</h3>", "<kbd>Tab</kbd><kbd>Enter</kbd>")

	s.Help.OwnKeys = true
	if html := render(t, layout.Dialogs(s, testPage())); strings.Contains(html, "mk-keys") {
		t.Error("the help with its own keys has a Keys section")
	}

	html = render(t, layout.KeysTable(s))
	contains(t, html, `<table class="mk-keys">`, "<kbd>Tab</kbd>")
}

func TestManifestLinkSendsCookies(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Manifest = "/manifest.webmanifest"

	contains(
		t,
		render(t, layout.Shell(s, testPage())),
		"rel=\"manifest\" href=\"/manifest.webmanifest\" crossorigin=\"use-credentials\"",
	)
}

func TestInstallItem(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	if html := render(t, layout.Shell(s, testPage())); strings.Contains(html, "data-mk-install") {
		t.Error("a site without Install has the install item")
	}

	s.Install = &layout.Install{
		URL: "https://root.example/", ID: "https://root.example/",
		Manifest: "https://root.example/manifest.webmanifest",
	}
	html := render(t, layout.Shell(s, testPage()))
	contains(
		t,
		html,
		`data-mk-install="https://root.example/"`,
		`data-url="https://root.example/"`,
		`data-manifest="https://root.example/manifest.webmanifest"`,
		`href="https://root.example/?install=1"`,
		"Install app",
	)

	if strings.Contains(html, `manifest.webmanifest" hidden`) {
		t.Error("the install item of another site is hidden")
	}

	s.Install.Root = true
	if html := render(
		t,
		layout.Shell(s, testPage()),
	); !strings.Contains(
		html,
		`href="https://root.example/" data-mk-install`,
	) ||
		!strings.Contains(html, "data-root") {
		t.Error("the install item of the root site links to the page itself, with data-root")
	}

	if html := render(
		t,
		layout.Shell(s, testPage()),
	); !strings.Contains(
		html,
		`manifest.webmanifest" hidden`,
	) {
		t.Error("the install item of the root site is not hidden by default")
	}
}

func TestDialogComponent(t *testing.T) {
	t.Parallel()

	inner := templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		return layout.DialogSection("Sources").
			Render(templ.WithChildren(ctx, templ.Raw("<ul>rows</ul>")), w)
	})
	ctx := templ.WithChildren(context.Background(), inner)

	var b strings.Builder
	err := layout.Dialog("own-manage", "Your decks", layout.DialogOptions{
		Class:     "own",
		BodyClass: "wide",
		Page:      "/own",
		Attrs:     templ.Attributes{"data-x": "1"},
	}).Render(ctx, &b)
	if err != nil {
		t.Fatal(err)
	}

	contains(
		t,
		b.String(),
		`<dialog id="own-manage" class="mk-dialog own" aria-labelledby="own-manage-title" data-x="1">`,
		`<h2 id="own-manage-title">Your decks</h2>`,
		`class="mk-icon-btn mk-dialog-page" href="/own"`,
		`<button type="button" class="mk-icon-btn mk-close" data-mk-close aria-label="Close" title="Close (Esc)">`,
		`<div class="mk-dialog-body wide">`,
		`<section class="mk-dialog-section"><h3>Sources</h3><ul>rows</ul></section>`,
	)
}
