package theme

import (
	"bytes"
	"image"
	imgcolor "image/color"
	"math"
	"strings"
	"testing"
)

func TestRatio(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		a, b string
		want float64
	}{
		{"#000000", "#ffffff", 21},
		{"#ffffff", "#000000", 21},
		{"#777777", "#777777", 1},
		// The WCAG example: #767676 on white is the darkest gray that passes
		// 4.5:1.
		{"#767676", "#ffffff", 4.54},
	} {
		if got := Ratio(tc.a, tc.b); math.Abs(got-tc.want) > 0.01 {
			t.Errorf("Ratio(%s, %s) = %.3f, want %.2f", tc.a, tc.b, got, tc.want)
		}
	}
	if got := Ratio("#zzzzzz", "#000000"); got != 0 {
		t.Errorf("Ratio of a bad color = %v, want 0", got)
	}
}

// Every seed, even one at the edge of the gamut, gives a theme that passes
// every pair in both modes.
func TestBuildPassesContrast(t *testing.T) {
	t.Parallel()
	seeds := []string{
		"#f5a623", "#ffff00", "#0000ff", "#ff0000", "#00ff00",
		"#000000", "#ffffff", "#808080", "#393752", "#e0dab9",
	}
	for _, v := range []Variant{TonalSpot, Fidelity, Vibrant, Content, Expressive, Neutral} {
		for _, m := range []Mode{Dark, Light} {
			for _, seed := range seeds {
				th, err := Build(
					Spec{Name: "x", Seed: seed, Accent: "#1f7f58", Neutral: "#2b1d33", Variant: v},
					m,
				)
				if err != nil {
					t.Fatalf("%s %s %s: %v", v, m, seed, err)
				}
				if f := Check(th); len(f) > 0 {
					t.Errorf("%s %s %s: %v", v, m, seed, f)
				}
				for _, r := range Roles {
					if len(th.Colors[r]) != 7 {
						t.Errorf("%s %s %s: role %s is %q", v, m, seed, r, th.Colors[r])
					}
				}
			}
		}
	}
}

func TestBuildRejectsBadSpecs(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		spec Spec
		mode Mode
	}{
		{"name", Spec{Name: "Bad Name", Seed: "#000000"}, Dark},
		{"seed", Spec{Name: "x", Seed: "orange"}, Dark},
		{"short seed", Spec{Name: "x", Seed: "#fff"}, Dark},
		{"accent", Spec{Name: "x", Seed: "#000000", Accent: "#12"}, Dark},
		{"neutral", Spec{Name: "x", Seed: "#000000", Neutral: "x"}, Dark},
		{"variant", Spec{Name: "x", Seed: "#000000", Variant: "loud"}, Dark},
		{"mode", Spec{Name: "x", Seed: "#000000"}, "dim"},
	} {
		if _, err := Build(tc.spec, tc.mode); err == nil {
			t.Errorf("%s: Build accepted %+v", tc.name, tc.spec)
		}
	}
}

func TestBuildAllRejectsDuplicates(t *testing.T) {
	t.Parallel()
	specs := []Spec{{Name: "a", Seed: "#f5a623"}, {Name: "a", Seed: "#0000ff"}}
	if _, err := BuildAll(specs, Dark); err == nil || !strings.Contains(err.Error(), "duplicate") {
		t.Errorf("BuildAll error = %v, want a duplicate name error", err)
	}
}

// The accent sets the tertiary hue, and the neutral sets the surface hue.
func TestAccentAndNeutral(t *testing.T) {
	t.Parallel()
	plain, err := Build(Spec{Name: "a", Seed: "#d46932", Variant: Fidelity}, Dark)
	if err != nil {
		t.Fatal(err)
	}
	set, err := Build(
		Spec{Name: "a", Seed: "#d46932", Accent: "#1f7f58", Neutral: "#2b1d33", Variant: Fidelity},
		Dark,
	)
	if err != nil {
		t.Fatal(err)
	}
	hue := func(c string) float64 {
		a, _ := parseHex(c)
		return a.ToHct().Hue
	}
	if d := hueDistance(hue(set.Colors[Tertiary]), hue("#1f7f58")); d > 15 {
		t.Errorf("tertiary %s is %.0f degrees from the accent", set.Colors[Tertiary], d)
	}
	if d := hueDistance(hue(set.Colors[SurfaceContainerHighest]), hue("#2b1d33")); d > 15 {
		t.Errorf(
			"surface %s is %.0f degrees from the neutral",
			set.Colors[SurfaceContainerHighest],
			d,
		)
	}
	if plain.Colors[Tertiary] == set.Colors[Tertiary] {
		t.Error("the accent did not change the tertiary role")
	}
}

func testThemes(t *testing.T) []Theme {
	t.Helper()
	themes, err := BuildAll([]Spec{
		{Name: "default", Label: "Default", Seed: "#f5a623"},
		{Name: "dis", Label: `Dis "the" house`, Seed: "#ce2e74"},
	}, Dark)
	if err != nil {
		t.Fatal(err)
	}
	return themes
}

func TestWriteCSS(t *testing.T) {
	t.Parallel()
	themes := testThemes(t)
	var b bytes.Buffer
	if err := WriteCSS(&b, themes, "default"); err != nil {
		t.Fatal(err)
	}
	css := b.String()
	for _, want := range []string{
		generated,
		":root,\n[data-theme=\"default\"] {",
		"\n[data-theme=\"dis\"] {",
		"color-scheme: dark;",
		"--on-surface-variant: #",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS does not contain %q", want)
		}
	}
	if n := strings.Count(css, "--primary:"); n != 2 {
		t.Errorf("CSS sets --primary %d times, want 2", n)
	}
	if err := WriteCSS(&b, themes, "nope"); err == nil {
		t.Error("WriteCSS accepted an unknown default")
	}
}

func TestWriteTailwind(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := WriteTailwind(&b); err != nil {
		t.Fatal(err)
	}
	for _, r := range Roles {
		want := "--color-" + string(r) + ": var(--" + string(r) + ");"
		if !bytes.Contains(b.Bytes(), []byte(want)) {
			t.Errorf("Tailwind theme does not contain %q", want)
		}
	}
}

func TestWriteScript(t *testing.T) {
	t.Parallel()
	themes := testThemes(t)
	var b bytes.Buffer
	if err := WriteScript(
		&b,
		themes,
		"default",
		Cookie{Name: "kf-theme", Domain: "keyforge.cards"},
	); err != nil {
		t.Fatal(err)
	}
	js := b.String()
	for _, want := range []string{
		`"cookie": "kf-theme",`,
		`"domain": "keyforge.cards",`,
		`"fallback": "default",`,
		`["default", "Default"],`,
		// The label is JSON-escaped.
		`["dis", "Dis \"the\" house"],`,
		"globalThis.mklvTheme",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("script does not contain %q", want)
		}
	}
	if strings.Contains(js, "CONFIG") {
		t.Error("script still contains the CONFIG placeholder")
	}
	if err := WriteScript(&b, themes, "default", Cookie{Name: "a cookie"}); err == nil {
		t.Error("WriteScript accepted a bad cookie name")
	}
	if err := WriteScript(&b, themes, "nope", Cookie{Name: "a"}); err == nil {
		t.Error("WriteScript accepted an unknown default")
	}
}

func TestWritePreview(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := WritePreview(&b, testThemes(t)); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(b.Bytes(), []byte("Dis &#34;the&#34; house")) {
		t.Error("preview does not escape the label")
	}
}

// An icon of 60% orange, 30% green and 10% gray, on a clear background.
func testIcon() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 100, 12))
	for x := range 100 {
		var c imgcolor.NRGBA
		switch {
		case x < 60:
			c = imgcolor.NRGBA{0xd4, 0x69, 0x32, 0xff}
		case x < 90:
			c = imgcolor.NRGBA{0x1f, 0x7f, 0x58, 0xff}
		default:
			c = imgcolor.NRGBA{0x80, 0x80, 0x80, 0xff}
		}
		for y := range 10 {
			img.Set(x, y, c)
		}
		// Two rows of clear pixels that Seeds must skip.
		img.Set(x, 10, imgcolor.NRGBA{0x00, 0x00, 0xff, 0x00})
		img.Set(x, 11, imgcolor.NRGBA{0x00, 0x00, 0xff, 0x10})
	}
	return img
}

func TestSeedsAndPick(t *testing.T) {
	t.Parallel()
	all, families := Seeds(testIcon(), 8)
	if len(all) != 3 {
		t.Fatalf("got %d clusters, want 3: %+v", len(all), all)
	}
	if all[0].Color != "#d46932" || math.Abs(all[0].Share-0.6) > 0.001 {
		t.Errorf("first cluster = %+v, want #d46932 at 60%%", all[0])
	}
	// The gray has no chroma, so it is in no family.
	if len(families) != 2 {
		t.Fatalf("got %d families, want 2: %+v", len(families), families)
	}
	seed, accent := Pick(families)
	if seed != "#d46932" || accent != "#1f7f58" {
		t.Errorf("Pick = %s, %s; want #d46932, #1f7f58", seed, accent)
	}
}

func TestPickSkipsAWeakAccent(t *testing.T) {
	t.Parallel()
	fs := []Family{
		{Seed: Swatch{Color: "#aaaaaa"}, Weight: 10},
		{Seed: Swatch{Color: "#bbbbbb"}, Weight: 1.9},
	}
	if seed, accent := Pick(fs); seed != "#aaaaaa" || accent != "" {
		t.Errorf("Pick = %q, %q; want #aaaaaa and no accent", seed, accent)
	}
	if seed, accent := Pick(nil); seed != "" || accent != "" {
		t.Errorf("Pick(nil) = %q, %q; want empty", seed, accent)
	}
}

func TestSeedsOfAClearImage(t *testing.T) {
	t.Parallel()
	all, families := Seeds(image.NewNRGBA(image.Rect(0, 0, 4, 4)), 8)
	if all != nil || families != nil {
		t.Errorf("Seeds of a clear image = %v, %v; want nil", all, families)
	}
}

func TestFamiliesWrapHue(t *testing.T) {
	t.Parallel()
	fs := Families([]Swatch{
		{Color: "#a", Hue: 355, Chroma: 40, Share: 0.5},
		{Color: "#b", Hue: 5, Chroma: 40, Share: 0.3},
		{Color: "#c", Hue: 180, Chroma: 40, Share: 0.2},
	})
	if len(fs) != 2 || len(fs[0].Swatches) != 2 {
		t.Errorf("hues 355 and 5 are not one family: %+v", fs)
	}
}
