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
	if err := WriteCSS(&b, themes, "default", Dark); err != nil {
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
	if err := WriteCSS(&b, themes, "nope", Dark); err == nil {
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
	if err := WriteScript(&b, themes, Script{
		Default: "default",
		Mode:    Dark,
		Cookie:  Cookie{Name: "kf-theme", Domain: "keyforge.cards"},
	}); err != nil {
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
	if err := WriteScript(
		&b,
		themes,
		Script{Default: "default", Mode: Dark, Cookie: Cookie{Name: "a cookie"}},
	); err == nil {
		t.Error("WriteScript accepted a bad cookie name")
	}
	if err := WriteScript(
		&b,
		themes,
		Script{Default: "nope", Mode: Dark, Cookie: Cookie{Name: "a"}},
	); err == nil {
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

// A card-like image: a red banner with white text at the top half, and a
// gray band at the bottom half.
func testBanner(red imgcolor.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, 40, 20))
	for x := range 40 {
		for y := range 20 {
			c := imgcolor.NRGBA{0x80, 0x80, 0x80, 0xff}
			if y < 10 {
				c = red
				if x%5 == 0 {
					c = imgcolor.NRGBA{0xff, 0xff, 0xff, 0xff}
				}
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func TestRegionRect(t *testing.T) {
	t.Parallel()
	got := Region{0.25, 0.5, 0.75, 1}.Rect(image.Rect(10, 20, 50, 40))
	if want := image.Rect(20, 30, 40, 40); got != want {
		t.Errorf("Rect = %v, want %v", got, want)
	}
}

func TestSample(t *testing.T) {
	t.Parallel()
	imgs := []image.Image{
		testBanner(imgcolor.NRGBA{0xbd, 0x22, 0x22, 0xff}),
		testBanner(imgcolor.NRGBA{0xbd, 0x22, 0x22, 0xff}),
	}
	// The banner: the white text has no chroma, so the red wins.
	s, err := Sample(imgs, Region{0, 0, 1, 0.5}, Vivid)
	if err != nil {
		t.Fatal(err)
	}
	if s.Color != "#bd2222" {
		t.Errorf("banner = %+v, want #bd2222", s)
	}
	// The gray band has no hue family, so Sample gives its most common color.
	s, err = Sample(imgs, Region{0, 0.5, 1, 1}, Vivid)
	if err != nil {
		t.Fatal(err)
	}
	if s.Color != "#808080" {
		t.Errorf("band = %+v, want #808080", s)
	}
}

func TestSampleRejectsBadRegions(t *testing.T) {
	t.Parallel()
	imgs := []image.Image{testBanner(imgcolor.NRGBA{0xbd, 0x22, 0x22, 0xff})}
	for _, r := range []Region{{0.5, 0, 0.5, 1}, {0, 0, 1.5, 1}, {-0.1, 0, 1, 1}} {
		if _, err := Sample(imgs, r, Common); err == nil {
			t.Errorf("Sample accepted region %v", r)
		}
	}
	if _, err := Sample(nil, Region{0, 0, 1, 1}, Common); err == nil {
		t.Error("Sample accepted no images")
	}
}

func TestWritePreviewShowsTheSource(t *testing.T) {
	t.Parallel()
	themes, err := BuildAll([]Spec{{
		Name: "a", Label: "A", Seed: "#bd2222", Secondary: "#3a7c59", Tertiary: "#f17241",
		Source: "https://example.com/card.webp?a=1&b=2",
	}}, Dark)
	if err != nil {
		t.Fatal(err)
	}
	var b bytes.Buffer
	if err := WritePreview(&b, themes); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`src="https://example.com/card.webp?a=1&amp;b=2"`, "seed #bd2222", "secondary #3a7c59", "tertiary #f17241",
	} {
		if !bytes.Contains(b.Bytes(), []byte(want)) {
			t.Errorf("preview has no %q", want)
		}
	}
}

// Fidelity keeps the secondary and tertiary inputs as their containers,
// with readable text on them. Other variants make their own containers.
func TestFidelityKeepsTheInputColors(t *testing.T) {
	t.Parallel()
	spec := Spec{
		Name: "a", Seed: "#b92d2e", Secondary: "#a5a9ac", Tertiary: "#e9dab8",
		Variant: Fidelity,
	}
	for _, m := range []Mode{Dark, Light} {
		th, err := Build(spec, m)
		if err != nil {
			t.Fatal(err)
		}
		if th.Colors[SecondaryContainer] != "#a5a9ac" ||
			th.Colors[TertiaryContainer] != "#e9dab8" {
			t.Errorf("%s: containers = %s, %s; want the inputs", m,
				th.Colors[SecondaryContainer], th.Colors[TertiaryContainer])
		}
		for _, p := range [][2]Role{
			{OnSecondaryContainer, SecondaryContainer},
			{OnTertiaryContainer, TertiaryContainer},
		} {
			if r := Ratio(th.Colors[p[0]], th.Colors[p[1]]); r < TextMin {
				t.Errorf("%s: %s on %s is %.2f:1", m, p[0], p[1], r)
			}
		}
	}
	spec.Variant = TonalSpot
	th, err := Build(spec, Dark)
	if err != nil {
		t.Fatal(err)
	}
	if th.Colors[SecondaryContainer] == "#a5a9ac" {
		t.Error("tonal-spot kept the secondary input as its container")
	}
}

// The secondary input sets the secondary hue.
func TestSecondary(t *testing.T) {
	t.Parallel()
	th, err := Build(Spec{Name: "a", Seed: "#b2472d", Secondary: "#4f8567"}, Dark)
	if err != nil {
		t.Fatal(err)
	}
	a, _ := parseHex(th.Colors[Secondary])
	b, _ := parseHex("#4f8567")
	if d := hueDistance(a.ToHct().Hue, b.ToHct().Hue); d > 15 {
		t.Errorf("secondary %s is %.0f degrees from the input", th.Colors[Secondary], d)
	}
}

func TestTertiaryAndAccentConflict(t *testing.T) {
	t.Parallel()
	_, err := Build(Spec{Name: "a", Seed: "#b2472d", Tertiary: "#4f8567", Accent: "#4f8567"}, Dark)
	if err == nil {
		t.Error("Build accepted both tertiary and accent")
	}
}

func testModeThemes(t *testing.T) []Theme {
	t.Helper()
	specs := []Spec{
		{Name: "dis", Label: "Dis", Seed: "#ce2e74"},
		{Name: "default", Label: "Default", Seed: "#f5a623"},
	}
	dark, err := BuildAll(specs, Dark)
	if err != nil {
		t.Fatal(err)
	}
	light, err := BuildAll(specs, Light)
	if err != nil {
		t.Fatal(err)
	}
	return append(dark, light...)
}

func TestWriteCSSModes(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := WriteCSS(&b, testModeThemes(t), "default", Dark); err != nil {
		t.Fatal(err)
	}
	css := b.String()
	order := []string{
		":root,\n[data-theme=\"default\"] {",
		"\n[data-theme=\"dis\"] {",
		":root[data-mode=\"light\"],\n[data-theme=\"default\"][data-mode=\"light\"] {",
		"\n[data-theme=\"dis\"][data-mode=\"light\"] {",
	}
	at := -1
	for _, want := range order {
		i := strings.Index(css, want)
		if i < 0 {
			t.Fatalf("CSS does not contain %q", want)
		}
		// :root[data-mode] has the specificity of [data-theme][data-mode],
		// so the default theme must come first.
		if i < at {
			t.Errorf("%q is out of order", want)
		}
		at = i
	}
	if !strings.Contains(css, "color-scheme: light;") {
		t.Error("CSS has no light color scheme")
	}
	if err := WriteCSS(&b, testModeThemes(t), "default", "sepia"); err == nil {
		t.Error("WriteCSS accepted a mode with no themes")
	}
	partial := testModeThemes(t)[:3]
	if err := WriteCSS(&b, partial, "default", Dark); err == nil {
		t.Error("WriteCSS accepted a mode with no default theme")
	}
}

func TestWriteScriptModes(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	err := WriteScript(&b, testModeThemes(t), Script{
		Default:    "default",
		Mode:       Dark,
		Cookie:     Cookie{Name: "kf-theme"},
		FaviconURL: "/static/icons/",
	})
	if err != nil {
		t.Fatal(err)
	}
	js := b.String()
	for _, want := range []string{
		`"mode": "dark",`, `"modes": ["dark", "light"],`, "data-mode-picker", "setMode",
		`"favicon": "/static/icons/",`, `link[rel~="icon"]`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("script does not contain %q", want)
		}
	}
	// Each theme is listed once, not once per mode.
	if n := strings.Count(js, `["dis", "Dis"]`); n != 1 {
		t.Errorf("script lists dis %d times, want 1", n)
	}
}

func TestWritePreviewPairsTheModes(t *testing.T) {
	t.Parallel()
	var b bytes.Buffer
	if err := WritePreview(&b, testModeThemes(t)); err != nil {
		t.Fatal(err)
	}
	page := b.String()
	if n := strings.Count(page, `<div class="pair">`); n != 2 {
		t.Errorf("preview has %d theme rows, want 2", n)
	}
	if n := strings.Count(page, `<section class="t"`); n != 4 {
		t.Errorf("preview has %d tiles, want 4", n)
	}
}

// 70% gray and 30% red: Common reads the gray, Vivid reads the red.
func TestSampleMethods(t *testing.T) {
	t.Parallel()
	img := image.NewNRGBA(image.Rect(0, 0, 10, 10))
	for x := range 10 {
		for y := range 10 {
			c := imgcolor.NRGBA{0xa5, 0xa9, 0xac, 0xff}
			if x >= 7 {
				c = imgcolor.NRGBA{0x7f, 0x28, 0x24, 0xff}
			}
			img.Set(x, y, c)
		}
	}
	imgs := []image.Image{img}
	for m, want := range map[Method]string{Common: "#a5a9ac", Vivid: "#7f2824"} {
		s, err := Sample(imgs, Region{0, 0, 1, 1}, m)
		if err != nil {
			t.Fatal(err)
		}
		if s.Color != want {
			t.Errorf("%s = %s, want %s", m, s.Color, want)
		}
	}
	if _, err := Sample(imgs, Region{0, 0, 1, 1}, "median"); err == nil {
		t.Error("Sample accepted an unknown method")
	}
}

// Three red banners and one cream banner: the cream one does not count.
func TestSampleSkipsAnOddImage(t *testing.T) {
	t.Parallel()
	red := imgcolor.NRGBA{0xbd, 0x22, 0x22, 0xff}
	imgs := []image.Image{
		testBanner(red),
		testBanner(imgcolor.NRGBA{0xe0, 0xd8, 0xb8, 0xff}),
		testBanner(red),
		testBanner(red),
	}
	s, err := Sample(imgs, Region{0, 0, 1, 0.5}, Common)
	if err != nil {
		t.Fatal(err)
	}
	if s.Color != "#bd2222" {
		t.Errorf("Sample = %s, want #bd2222", s.Color)
	}
}

func TestWriteFavicon(t *testing.T) {
	t.Parallel()
	th := testThemes(t)[1]
	var b bytes.Buffer
	tmpl := `<svg><rect fill="{{primary-container}}"/><path stroke="{{on-primary-container}}"/></svg>`
	if err := WriteFavicon(&b, tmpl, th); err != nil {
		t.Fatal(err)
	}
	want := `<svg><rect fill="` + th.Colors[PrimaryContainer] + `"/><path stroke="` +
		th.Colors[OnPrimaryContainer] + `"/></svg>`
	if b.String() != want {
		t.Errorf("favicon = %s, want %s", b.String(), want)
	}
	if err := WriteFavicon(&b, `<svg fill="{{brand}}"/>`, th); err == nil {
		t.Error("WriteFavicon accepted a placeholder that is not a role")
	}
}
