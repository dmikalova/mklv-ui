package layout_test

import (
	"crypto/sha256"
	"encoding/base64"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/layout"
)

// TestInlineHashes checks that each inline script and style element of a
// whole page has its hash in InlineHashes, so a strict policy allows it.
func TestInlineHashes(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.TZ = true
	s.HeadingFont = &layout.HeadingFont{
		Family: "Teuton",
		File:   layout.Font{Name: "css/app.css", Type: "font/woff"},
	}

	scripts, styles, err := s.InlineHashes()
	if err != nil {
		t.Fatal(err)
	}

	if len(scripts) == 0 || len(styles) == 0 {
		t.Fatalf("scripts %v, styles %v", scripts, styles)
	}

	page := render(t, layout.Shell(s, layout.Page{Title: "Troll"}))
	el := regexp.MustCompile(`(?s)<(script|style)(\s[^>]*)?>(.*?)</(?:script|style)>`)
	n := 0

	for _, m := range el.FindAllStringSubmatch(page, -1) {
		if m[3] == "" || regexp.MustCompile(`src=|type="application/ld\+json"`).MatchString(m[2]) {
			continue
		}

		n++
		sum := sha256.Sum256([]byte(m[3]))
		src := "'sha256-" + base64.StdEncoding.EncodeToString(sum[:]) + "'"

		list := styles
		if m[1] == "script" {
			list = scripts
		}

		if !slices.Contains(list, src) {
			t.Errorf("inline %s %.60q has no hash", m[1], m[3])
		}
	}

	if n == 0 {
		t.Fatal("the page has no inline element")
	}
}

// TestAccount checks the account slot of a shared sign-in service: the
// hidden link with its URLs and the script, and that Page.Account wins.
func TestAccount(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Account = &layout.Account{
		Me:      "https://login.example/api/me",
		Refresh: "https://login.example/refresh",
		SignIn:  "https://login.example/?return=",
	}

	if page := render(t, layout.Shell(s, layout.Page{})); strings.Contains(page, "data-mk-admin") {
		t.Error("an Account without Admin has an Admin item")
	}

	s.Account.Admin = "https://admin.example/"
	s.Account.SignOut = "https://login.example/api/logout"

	page := render(t, layout.Shell(s, layout.Page{}))
	if strings.Contains(page, "views.js") {
		t.Error("an Account without Views loads views.js")
	}

	s.Account.Views = "https://login.example/api/view"
	page = render(t, layout.Shell(s, layout.Page{}))
	contains(t, page, `js/views.js`, `data-url="https://login.example/api/view"`)

	contains(
		t,
		page,
		`data-me="https://login.example/api/me"`,
		`data-refresh="https://login.example/refresh"`,
		`js/account.js`,
		`<span class="mk-account-label">Sign in</span>`,
		`<span class="mk-avatar" hidden>`,
		`<a class="mk-item" role="menuitem" href="https://admin.example/" data-mk-admin hidden>`,
		`<button type="button" class="mk-item" role="menuitem" data-mk-signout="https://login.example/api/logout" hidden>`,
	)

	// The feedback form has the follow-up choice, hidden until account.js
	// knows the reader.
	contains(t, page, `<fieldset class="mk-feedback-contact" data-mk-feedback-contact hidden>`)

	own := render(t, layout.Shell(s, layout.Page{Account: templ.Raw(`<b>me</b>`)}))
	if !strings.Contains(own, "<b>me</b>") || strings.Contains(own, "data-mk-account") {
		t.Error("Page.Account must take the place of the shared slot")
	}

	if page := render(
		t,
		layout.Shell(testSite(t), layout.Page{}),
	); strings.Contains(
		page,
		"account.js",
	) {
		t.Error("a site without Account loads account.js")
	}

	if strings.Contains(
		render(t, layout.Shell(testSite(t), layout.Page{})),
		"data-mk-feedback-contact",
	) {
		t.Error("a site without Account offers a follow-up")
	}
}
