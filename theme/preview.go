package theme

import (
	"fmt"
	"html"
	"io"
	"strings"
)

// WritePreview writes a standalone HTML page that shows each theme: a sample
// of text and controls on the theme's surfaces, every role's color, and the
// contrast ratio of every pair that Check tests, lowest first.
func WritePreview(w io.Writer, themes []Theme) error {
	var b strings.Builder
	b.WriteString(`<!doctype html><html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Theme preview</title><style>
body{margin:0;font:14px/1.4 system-ui,sans-serif;background:#111;color:#eee;padding:16px}
.grid{display:grid;gap:16px;grid-template-columns:repeat(auto-fill,minmax(320px,1fr))}
.t{background:var(--surface);color:var(--on-surface);border-radius:12px;padding:16px;border:1px solid var(--outline-variant)}
.t h2{margin:0 0 4px;color:var(--primary)}
.muted{color:var(--on-surface-variant)}
.card{background:var(--surface-container-high);border-radius:8px;padding:10px;margin:10px 0}
.btn{display:inline-block;border-radius:8px;padding:6px 12px;margin:2px 4px 2px 0;font-weight:600}
.p{background:var(--primary);color:var(--on-primary)}
.pc{background:var(--primary-container);color:var(--on-primary-container)}
.sc{background:var(--secondary-container);color:var(--on-secondary-container)}
.tc{background:var(--tertiary-container);color:var(--on-tertiary-container)}
.o{border:1px solid var(--outline);color:var(--primary)}
.sw{display:grid;grid-template-columns:repeat(8,1fr);gap:2px;margin:10px 0}
.sw span{height:22px;border-radius:3px}
details{font:12px ui-monospace,monospace}
.src{float:right;height:150px;border-radius:6px;margin:0 0 8px 8px}
.in{display:flex;flex-wrap:wrap;gap:4px 12px;margin:6px 0;font:12px ui-monospace,monospace}
.in i{display:inline-block;width:12px;height:12px;border-radius:3px;margin-right:4px;vertical-align:-2px;outline:1px solid var(--outline-variant)}
</style></head><body><div class="grid">
`)
	for _, t := range themes {
		fmt.Fprintf(&b, `<section class="t" style="%s">`, styleFor(t))
		if t.Source != "" {
			fmt.Fprintf(&b, `<img class="src" src="%s" alt="" loading="lazy">`,
				html.EscapeString(t.Source))
		}
		fmt.Fprintf(&b, `<h2>%s</h2><div class="muted">%s · contrast level %.2f</div>`,
			html.EscapeString(t.Label), t.Mode, t.Contrast)
		b.WriteString(`<div class="in">`)
		for _, in := range []struct{ name, color string }{
			{"seed", t.Seed}, {"accent", t.Accent}, {"neutral", t.Neutral},
		} {
			if in.color != "" {
				fmt.Fprintf(&b, `<span><i style="background:%s"></i>%s %s</span>`,
					in.color, in.name, in.color)
			}
		}
		b.WriteString(`</div>`)
		b.WriteString(
			`<div class="card">Body text on a card. <span class="muted">Muted text.</span> <a style="color:var(--primary)">A link</a></div>`,
		)
		b.WriteString(
			`<span class="btn p">Primary</span><span class="btn pc">Container</span><span class="btn sc">Secondary</span><span class="btn tc">Tertiary</span><span class="btn o">Outline</span>`,
		)
		b.WriteString(`<div class="sw">`)
		for _, r := range Roles {
			fmt.Fprintf(
				&b,
				`<span title="%s %s" style="background:%s"></span>`,
				r,
				t.Colors[r],
				t.Colors[r],
			)
		}
		b.WriteString(`</div><details><summary>Lowest contrast pairs</summary>`)
		for _, p := range lowest(t, 6) {
			fmt.Fprintf(&b, "<div>%.2f:1 %s on %s (min %.1f)</div>", p.Ratio, p.Fg, p.Bg, p.Min)
		}
		b.WriteString("</details></section>\n")
	}
	b.WriteString("</div></body></html>\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func styleFor(t Theme) string {
	parts := make([]string, len(Roles))
	for i, r := range Roles {
		parts[i] = fmt.Sprintf("--%s:%s", r, t.Colors[r])
	}
	return strings.Join(parts, ";")
}

// lowest returns the n pairs with the lowest ratio over their minimum.
func lowest(t Theme, n int) []Failure {
	all := make([]Failure, 0, len(Pairs))
	for _, p := range Pairs {
		all = append(all, Failure{p, Ratio(t.Colors[p.Fg], t.Colors[p.Bg])})
	}
	for i := range all {
		for j := i + 1; j < len(all); j++ {
			if all[j].Ratio/all[j].Min < all[i].Ratio/all[i].Min {
				all[i], all[j] = all[j], all[i]
			}
		}
	}
	return all[:min(n, len(all))]
}
