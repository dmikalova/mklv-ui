package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func TestWithSideNav(t *testing.T) {
	var b bytes.Buffer

	nav := SideNav{Label: "Pages", Links: []NavLink{
		{Href: "/", Label: "All"},
		{Href: "/inbox", Label: "Inbox", Badge: "3"},
		{Href: "/doc", Label: "Doc", Children: []NavLink{
			{Href: "/doc/edit", Label: "Edit", Current: true},
		}},
		{Href: "https://x.test", Label: "Out", External: true},
	}, Groups: [][]NavLink{{{Href: "/more", Label: "More"}}},
		Footer: []NavLink{{Href: "/settings", Label: "Settings", Icon: "gear"}}}

	ctx := templ.WithChildren(context.Background(), templ.Raw("<p>body</p>"))
	if err := WithSideNav(nav).Render(ctx, &b); err != nil {
		t.Fatal(err)
	}

	got := b.String()
	for _, want := range []string{
		`<nav class="mk-sidenav" aria-label="Pages">`,
		`<a href="/"><span class="mk-sidenav-label">All</span></a>`,
		`<span class="mk-sidenav-badge">3</span>`,
		`<ul><li><a href="/doc/edit" aria-current="page">`,
		`target="_blank"><span class="mk-sidenav-label">Out</span>`,
		`(opens in a new tab)`,
		`<div class="mk-sidenav-main"><p>body</p></div>`,
		`<hr class="mk-sidenav-rule"><ul><li><a href="/more">`,
		`<div class="mk-sidenav-foot"><ul><li><a href="/settings"><svg`,
		`<span class="mk-sidenav-label">Settings</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}

	if strings.Count(got, `aria-current`) != 1 {
		t.Errorf("aria-current on more than the current link: %s", got)
	}
}
