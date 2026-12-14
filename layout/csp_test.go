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

	if page := render(
		t,
		layout.Shell(s, layout.Page{}),
	); strings.Contains(
		page,
		"<span>Admin</span>",
	) {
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

// TestReader checks the header of a reader that the server knows: the
// avatar, the menu items and the state for account-cache.js, in the first
// paint.
func TestReader(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Account = &layout.Account{
		Me:      "https://login.example/api/me",
		SignIn:  "https://login.example/?return=",
		Admin:   "https://admin.example/",
		SignOut: "https://login.example/api/logout",
	}

	unknown := render(t, layout.Shell(s, layout.Page{}))
	contains(
		t,
		unknown,
		`<script>// The first paint of the account items`,
		`<span class="mk-avatar" hidden>`,
	)

	if strings.Contains(unknown, `data-mk-reader="`) {
		t.Error("a page without a Reader has a server state")
	}

	in := render(t, layout.Shell(s, layout.Page{Reader: &layout.Reader{
		SignedIn:   true,
		Name:       "Ann",
		Image:      "https://img.example/a.webp",
		Style:      "width:200%",
		Admin:      true,
		Roles:      []string{"rulings-judge", "rulings-editor"},
		AccountURL: "https://login.example/account",
	}}))
	contains(
		t,
		in,
		`data-mk-reader="{&#34;v&#34;:1,&#34;in&#34;:true,&#34;name&#34;:&#34;Ann&#34;`,
		`class="mk-icon-btn mk-menu-button mk-has-avatar"`,
		`aria-label="Menu: Ann" title="Ann"`,
		`<span class="mk-burger" hidden>`,
		`<span class="mk-avatar"><img alt="" width="36" height="36" src="https://img.example/a.webp" style="width:200%;">`,
		`<span class="mk-person" hidden>`,
		`href="https://login.example/account" data-mk-account`,
		`<span class="mk-account-label">Account</span>`,
		`data-mk-admin>`,
		`&#34;roles&#34;:[&#34;rulings-editor&#34;,&#34;rulings-judge&#34;]`,
		`data-mk-signout="https://login.example/api/logout">`,
	)

	out := render(t, layout.Shell(s, layout.Page{Reader: &layout.Reader{}}))
	contains(
		t,
		out,
		`data-mk-reader="{&#34;v&#34;:1,&#34;in&#34;:false}"`,
		`<span class="mk-burger">`,
		`<span class="mk-account-label">Sign in</span>`,
		`data-mk-admin hidden>`,
		`data-mk-signout="https://login.example/api/logout" hidden>`,
	)

	scripts, _, err := s.InlineHashes()
	if err != nil {
		t.Fatal(err)
	}

	m := regexp.MustCompile(`(?s)<script>(// The first paint of the account items.*?)</script>`).
		FindStringSubmatch(in)
	if m == nil {
		t.Fatal("the header has no inline account-cache.js")
	}

	sum := sha256.Sum256([]byte(m[1]))
	if !slices.Contains(scripts, "'sha256-"+base64.StdEncoding.EncodeToString(sum[:])+"'") {
		t.Error("InlineHashes has no hash of account-cache.js")
	}
}

// TestAccountHint checks that the account item names the hint cookie for
// account-cache.js, and only when the site sets one.
func TestAccountHint(t *testing.T) {
	t.Parallel()

	s := testSite(t)
	s.Account = &layout.Account{
		Me:     "https://login.example/api/me",
		SignIn: "https://login.example/?return=",
	}

	if strings.Contains(render(t, layout.Shell(s, layout.Page{})), `data-hint="`) {
		t.Error("an Account without Hint has data-hint")
	}

	s.Account.Hint = "kf_signed_in"
	contains(t, render(t, layout.Shell(s, layout.Page{})), `data-hint="kf_signed_in"`)
}
