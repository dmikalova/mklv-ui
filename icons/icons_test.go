package icons_test

import (
	"context"
	"encoding/xml"
	"strings"
	"testing"

	"github.com/dmikalova/mklv-ui/icons"
)

func render(t *testing.T, icon icons.Icon, opts ...icons.Option) string {
	t.Helper()

	var b strings.Builder
	if err := icon(opts...).Render(context.Background(), &b); err != nil {
		t.Fatal(err)
	}

	return b.String()
}

// TestAll checks the style of every icon: a 24-unit view box, round strokes
// in currentColor, no fill, hidden from screen readers, and valid XML.
func TestAll(t *testing.T) {
	want := []string{
		"calendar",
		"chart",
		"chevron-down",
		"chevron-left",
		"chevron-right",
		"close",
		"code",
		"copy",
		"document",
		"download",
		"edit",
		"external",
		"feedback",
		"gear",
		"help",
		"home",
		"hourglass",
		"info",
		"language",
		"menu",
		"minus",
		"palette",
		"person",
		"plus",
		"print",
		"random",
		"search",
		"share",
		"shield",
		"shuffle",
		"today",
		"trash",
		"link",
		"flag",
		"merge",
		"archive",
		"check",
		"undo",
		"skip",
	}
	if len(icons.All) != len(want) {
		t.Errorf("%d icons, want %d", len(icons.All), len(want))
	}

	for _, name := range want {
		icon, ok := icons.All[name]
		if !ok {
			t.Errorf("no icon %s", name)

			continue
		}

		svg := render(t, icon)
		for _, attr := range []string{
			`viewBox="0 0 24 24"`,
			`aria-hidden="true"`,
			`fill="none"`,
			`stroke="currentColor"`,
			`stroke-linecap="round"`,
			`stroke-linejoin="round"`,
		} {
			if !strings.Contains(svg, attr) {
				t.Errorf("%s has no %s: %s", name, attr, svg)
			}
		}

		if !strings.Contains(svg, `class="mk-icon"`) {
			t.Errorf("%s has no mk-icon class: %s", name, svg)
		}

		for _, attr := range []string{"width=", "height=\"", "role="} {
			if strings.Contains(strings.SplitN(svg, ">", 2)[0], " "+attr) {
				t.Errorf("%s has %s without an option: %s", name, attr, svg)
			}
		}

		if err := xml.Unmarshal([]byte(svg), new(struct{})); err != nil {
			t.Errorf("%s is not valid XML: %v", name, err)
		}
	}
}

// TestDefaults pins the stroke widths of the site copies.
func TestDefaults(t *testing.T) {
	cases := map[string]string{
		"close":    "2",
		"random":   "2.2",
		"feedback": "2.2",
		"menu":     "2.4",
		"download": "2.4",
		"calendar": "2",
		"palette":  "2",
	}

	for name, stroke := range cases {
		if svg := render(t, icons.All[name]); !strings.Contains(svg, `stroke-width="`+stroke+`"`) {
			t.Errorf("%s: stroke width is not %s: %s", name, stroke, svg)
		}
	}

	if svg := render(
		t,
		icons.Close,
	); !strings.Contains(
		svg,
		`<path d="M6 6l12 12M18 6L6 18"></path>`,
	) {
		t.Errorf("Close = %s", svg)
	}
}

func TestOptions(t *testing.T) {
	svg := render(t, icons.Close, icons.Class("icon zoom-close"), icons.Size(16), icons.Stroke(3))

	for _, attr := range []string{
		`class="mk-icon icon zoom-close"`,
		`width="16"`,
		`height="16"`,
		`stroke-width="3"`,
		`aria-hidden="true"`,
	} {
		if !strings.Contains(svg, attr) {
			t.Errorf("no %s: %s", attr, svg)
		}
	}

	svg = render(t, icons.Search, icons.Label("Search <cards>"))
	if !strings.Contains(svg, `role="img"`) ||
		!strings.Contains(svg, `aria-label="Search &lt;cards&gt;"`) ||
		strings.Contains(svg, "aria-hidden") {
		t.Errorf("labeled icon = %s", svg)
	}
}
