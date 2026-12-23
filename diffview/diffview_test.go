package diffview

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

func render(t *testing.T, old, cur Side, parts []Part) string {
	t.Helper()

	var b bytes.Buffer
	if err := Panes(old, cur, parts).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

func TestPanes(t *testing.T) {
	parts := []Part{{Same, "A "}, {Delete, "old"}, {Insert, "new"}, {Same, " text."}}

	got := render(t, Side{Title: "Before"}, Side{Title: "After"}, parts)
	for _, want := range []string{
		`class="mk-diff-pane mk-diff-del"`, "Before", "A <mark>old</mark> text.",
		`class="mk-diff-pane mk-diff-ins"`, "After", "A <mark>new</mark> text.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}

	lone := render(t, Side{Title: "Live"}, Side{Hide: true}, []Part{{Same, "Kept."}})
	if strings.Contains(lone, "mk-diff-del") || strings.Contains(lone, "mk-diff-ins") ||
		!strings.Contains(lone, `class="mk-diff-pane"`) {
		t.Errorf("a lone unchanged pane is marked: %s", lone)
	}
}

func TestChanged(t *testing.T) {
	if Changed([]Part{{Same, "A"}, {Insert, " \n"}}) {
		t.Error("a space change is a change")
	}

	if !Changed([]Part{{Same, "A"}, {Insert, "B"}}) {
		t.Error("a word change is not a change")
	}
}

func TestInline(t *testing.T) {
	t.Parallel()

	var b bytes.Buffer
	if err := Inline(
		[]Part{{Same, "a "}, {Delete, "b"}, {Insert, "c"}},
	).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	if got, want := b.String(), `<span class="mk-diff-inline">a <del>b</del><ins>c</ins></span>`; got != want {
		t.Errorf("Inline = %s, want %s", got, want)
	}
}

func TestPaneAction(t *testing.T) {
	t.Parallel()

	act := templ.Raw(`<button type="button">Use this</button>`)
	out := render(
		t,
		Side{Title: "Old", Action: act},
		Side{Title: "New"},
		[]Part{{Delete, "a"}, {Insert, "b"}},
	)

	if !strings.Contains(
		out,
		`<div class="mk-diff-head"><h3 class="mk-diff-title">Old</h3><button type="button">Use this</button></div>`,
	) ||
		strings.Count(out, "Use this") != 1 {
		t.Errorf("panes = %s", out)
	}
}
