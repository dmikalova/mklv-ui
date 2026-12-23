package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestTabs(t *testing.T) {
	var b bytes.Buffer

	err := Tabs(TabBar{Label: "Pages", Sub: true, Tabs: []Tab{
		{Href: "/", Label: "All", Current: true},
		{Href: "/new", Label: "New"},
		{Href: "https://x.test", Label: "Out", External: true},
	}}).Render(context.Background(), &b)
	if err != nil {
		t.Fatal(err)
	}

	got := b.String()
	for _, want := range []string{
		`class="mk-tabs mk-tabs-sub" aria-label="Pages"`,
		`href="/" aria-current="page">All</a>`,
		`href="/new">New</a>`,
		`target="_blank">Out<span class="mk-ext" aria-hidden="true"></span><span class="mk-sr"> (opens in a new tab)</span>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in %s", want, got)
		}
	}
}
