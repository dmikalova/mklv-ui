package peek_test

import (
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/dmikalova/mklv-ui/peek"
)

func render(t *testing.T, c templ.Component) string {
	t.Helper()

	var b strings.Builder
	if err := c.Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func view() peek.View {
	return peek.View{
		Title: "Troll",
		Image: peek.Image{URL: "https://img.example/troll.webp"},
		Sections: []templ.Component{
			peek.Line(
				[]peek.Chip{
					{Text: "Brobnar", Icon: "https://img.example/brobnar.webp"},
					{Text: "Creature"},
				},
			),
			peek.Facts([]peek.Fact{
				{Label: "Power", Value: "8", Class: "kf-stat"},
				{Label: "Traits", Value: "Giant"},
			}),
			peek.Text([]string{"Reap: Troll heals 3 damage.", "Fight: Deal 2 damage."}),
			peek.Flavor("Big."),
			peek.Links(
				[]peek.Link{
					{URL: "https://gallery.example/card/troll", Label: "Open", NewTab: true},
				},
			),
		},
	}
}

func TestCard(t *testing.T) {
	html := render(t, peek.Card(view()))

	for _, want := range []string{
		`<div class="mk-card">`,
		`<img src="https://img.example/troll.webp" alt="Troll" width="300" height="420"`,
		`<h2 class="mk-card-title">Troll</h2>`,
		`<span class="mk-card-chip"><img class="mk-card-icon" src="https://img.example/brobnar.webp" alt=""`,
		`<dt>Power</dt><dd class="kf-stat">8</dd>`,
		`<dt>Traits</dt><dd>Giant</dd>`,
		`<p>Reap: Troll heals 3 damage.</p><p>Fight: Deal 2 damage.</p>`,
		`<p class="mk-card-flavor">Big.</p>`,
		`target="_blank" rel="noopener">Open<span class="mk-ext" aria-hidden="true"></span><span class="mk-sr"> (opens in a new tab)</span></a>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Card has no %s in\n%s", want, html)
		}
	}

	if strings.Contains(html, "mk-card-close") {
		t.Error("Card without Close has a close button")
	}
}

func TestCardOptions(t *testing.T) {
	v := view()
	v.H1 = true
	v.Close = true
	v.Image = peek.Image{
		URL:    "x.webp",
		Alt:    "Troll card",
		Width:  60,
		Height: 84,
		ID:     "zoom-img",
		Lazy:   true,
	}
	v.Attrs = templ.Attributes{"data-card": "troll-brobnar"}
	html := render(t, peek.Card(v))

	for _, want := range []string{
		`<div class="mk-card" data-card="troll-brobnar">`,
		`alt="Troll card" width="60" height="84"`,
		`id="zoom-img"`,
		`loading="lazy"`,
		`<h1 class="mk-card-title">Troll</h1>`,
		`class="mk-card-close" data-mk-close aria-label="Close"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("Card has no %s in\n%s", want, html)
		}
	}
}

// TestTitleURL checks that a TitleURL makes the title a link with the
// external link icon, in a new tab with TitleNewTab.
func TestTitleURL(t *testing.T) {
	v := view()
	v.TitleURL = "https://gallery.example/card/troll"

	html := render(t, peek.Card(v))
	if !strings.Contains(
		html,
		`<h2 class="mk-card-title"><a href="https://gallery.example/card/troll">Troll<svg class="mk-icon mk-card-ext"`,
	) {
		t.Errorf("no title link with the icon in %s", html)
	}

	// The Open link of the links line opens a new tab: check the title only.
	title, _, _ := strings.Cut(html, "</h2>")
	if strings.Contains(title, "opens in a new tab") {
		t.Errorf("new tab text on a same tab link in %s", title)
	}

	v.TitleNewTab = true

	html = render(t, peek.Card(v))
	if !strings.Contains(
		html,
		`<a href="https://gallery.example/card/troll" target="_blank" rel="noopener">Troll<svg class="mk-icon mk-card-ext"`,
	) {
		t.Errorf("no new tab title link in %s", html)
	}

	if !strings.Contains(html, `<span class="mk-sr">(opens in a new tab)</span></a></h2>`) {
		t.Errorf("no new tab text in %s", html)
	}

	v.TitleIcon = templ.Raw(`<i class="mk-card-ext"></i>`)
	v.TitleHint = "Decks with Troll"

	html = render(t, peek.Card(v))
	if !strings.Contains(
		html,
		`rel="noopener" title="Decks with Troll">Troll<i class="mk-card-ext"></i>`,
	) {
		t.Errorf("no site icon and hint in %s", html)
	}
}

func TestNoImage(t *testing.T) {
	html := render(t, peek.Card(peek.View{Title: "Missing"}))
	if !strings.Contains(html, `<span class="mk-card-noimage">Missing</span>`) {
		t.Errorf("no image box in %s", html)
	}
}

func TestDialogAndTemplate(t *testing.T) {
	d := render(t, peek.Dialog("peek-1", view()))
	if !strings.HasPrefix(d, `<dialog id="peek-1" class="mk-peek-dialog" aria-label="Troll">`) ||
		!strings.Contains(d, "mk-card-close") {
		t.Errorf("Dialog = %s", d)
	}

	tp := render(t, peek.Template("peek-1", view()))
	if !strings.HasPrefix(tp, `<template id="peek-1"><div class="mk-card">`) {
		t.Errorf("Template = %s", tp)
	}
}

func TestEmptySections(t *testing.T) {
	for name, c := range map[string]templ.Component{
		"Line":   peek.Line(nil),
		"Facts":  peek.Facts(nil),
		"Text":   peek.Text(nil),
		"Flavor": peek.Flavor(""),
		"Links":  peek.Links(nil),
		"More":   peek.More(),
	} {
		if html := render(t, c); html != "" {
			t.Errorf("%s of nothing = %q", name, html)
		}
	}
}

func TestHeading(t *testing.T) {
	if got := render(t, peek.Heading("Sets", false)); got != `<h3 class="mk-card-sub">Sets</h3>` {
		t.Errorf("Heading = %s", got)
	}

	if got := render(t, peek.Heading("Sets", true)); got != `<h2 class="mk-card-sub">Sets</h2>` {
		t.Errorf("Heading in a page = %s", got)
	}
}

func TestMore(t *testing.T) {
	got := render(t, peek.More(peek.Heading("Sets", false), peek.Flavor("Old.")))
	want := `<div class="mk-card-more"><h3 class="mk-card-sub">Sets</h3>` +
		`<p class="mk-card-flavor">Old.</p></div>`

	if got != want {
		t.Errorf("More = %s", got)
	}
}

func TestMaskChip(t *testing.T) {
	html := render(
		t,
		peek.Line([]peek.Chip{{Text: "Rare", Icon: "https://img.example/rare.svg", Mask: true}}),
	)
	want := `<span class="mk-card-icon mk-card-mask" style="--mk-icon:url(https://img.example/rare.svg);" aria-hidden="true"></span>`

	if !strings.Contains(html, want) {
		t.Errorf("Line = %s", html)
	}
}

func TestBelow(t *testing.T) {
	v := peek.View{Title: "Anger", Below: []templ.Component{peek.Flavor("Rulings.")}}

	got := render(t, peek.Card(v))
	if !strings.Contains(
		got,
		`</div><div class="mk-card-below"><p class="mk-card-flavor">Rulings.</p></div></div>`,
	) {
		t.Errorf("Card = %s", got)
	}

	if got := render(
		t,
		peek.Card(peek.View{Title: "Anger"}),
	); strings.Contains(
		got,
		"mk-card-below",
	) {
		t.Errorf("a view without Below has the part: %s", got)
	}
}
