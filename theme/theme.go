// Package theme turns seed colors into named color themes.
//
// A Spec names a theme and gives its seed colors. Build makes a Material
// dynamic color scheme from the Spec, reads the color roles from it, and
// checks every text and border pair against the WCAG 2 contrast minimums. If a
// pair fails, Build raises the Material contrast level and tries again.
//
// WriteCSS writes the themes as CSS custom properties, one rule per theme,
// selected by the data-theme attribute on the html element. WriteTailwind maps
// the same properties into a Tailwind 4 theme, so a page can use classes such
// as bg-surface and text-on-surface. WriteScript writes the script that keeps
// the reader's choice in a cookie that every site on a domain can read.
package theme

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/Nadim147c/material/v3/color"
	"github.com/Nadim147c/material/v3/dynamic"
	"github.com/Nadim147c/material/v3/palettes"
)

// Mode is the lightness of a theme.
type Mode string

// The modes.
const (
	Dark  Mode = "dark"
	Light Mode = "light"
)

// Variant is the Material scheme variant. It decides how much of the seed's
// chroma the roles keep.
type Variant string

// The variants. The Material documentation describes each one.
const (
	TonalSpot  Variant = "tonal-spot"
	Fidelity   Variant = "fidelity"
	Vibrant    Variant = "vibrant"
	Content    Variant = "content"
	Expressive Variant = "expressive"
	Neutral    Variant = "neutral"
)

var variants = map[Variant]dynamic.Variant{
	TonalSpot:  dynamic.VariantTonalSpot,
	Fidelity:   dynamic.VariantFidelity,
	Vibrant:    dynamic.VariantVibrant,
	Content:    dynamic.VariantContent,
	Expressive: dynamic.VariantExpressive,
	Neutral:    dynamic.VariantNeutral,
}

// Spec is the input for one theme.
type Spec struct {
	// Name is the theme's ID in the data-theme attribute and the cookie.
	Name string `json:"name"`
	// Label is the name that a theme picker shows.
	Label string `json:"label"`
	// Seed is the key color, as #rrggbb. The primary roles come from it.
	Seed string `json:"seed"`
	// Accent is an optional color, as #rrggbb. If set, the tertiary roles
	// take its hue and chroma in place of a hue that Material picks.
	Accent string `json:"accent,omitempty"`
	// Neutral is an optional color, as #rrggbb. If set, the surface and
	// outline roles take its hue, and its chroma up to NeutralChromaMax,
	// in place of the seed's.
	Neutral string `json:"neutral,omitempty"`
	// Variant is the Material scheme variant. The default is TonalSpot.
	Variant Variant `json:"variant,omitempty"`
	// Source is an optional URL of an image that the colors come from, such
	// as the image that Sample read. WritePreview shows it next to the
	// theme. Build does not read it.
	Source string `json:"source,omitempty"`
}

// NeutralChromaMax is the highest chroma that a Neutral color gives the
// surfaces. More chroma than this makes body text hard to read for a long
// time.
const NeutralChromaMax = 16.0

// Theme is a built theme: the color of every role in one mode.
type Theme struct {
	Spec
	Mode Mode
	// Contrast is the Material contrast level that passed the checks, from
	// 0 (standard) to 1 (highest).
	Contrast float64
	// Colors maps every role in Roles to a #rrggbb color.
	Colors map[Role]string
}

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// contrastLevels are the Material contrast levels that Build tries, in order.
var contrastLevels = []float64{0, 0.25, 0.5, 0.75, 1}

// Build makes the theme for a Spec in one mode. It returns an error if the
// Spec is not valid, or if no contrast level passes the checks in Pairs.
func Build(s Spec, m Mode) (Theme, error) {
	if !namePattern.MatchString(s.Name) {
		return Theme{}, fmt.Errorf(
			"theme name %q: use lowercase letters, digits and dashes",
			s.Name,
		)
	}
	if m != Dark && m != Light {
		return Theme{}, fmt.Errorf("theme %s: unknown mode %q", s.Name, m)
	}
	seed, err := parseHex(s.Seed)
	if err != nil {
		return Theme{}, fmt.Errorf("theme %s: seed: %w", s.Name, err)
	}
	accent, err := parseOptionalHex(s.Accent)
	if err != nil {
		return Theme{}, fmt.Errorf("theme %s: accent: %w", s.Name, err)
	}
	neutral, err := parseOptionalHex(s.Neutral)
	if err != nil {
		return Theme{}, fmt.Errorf("theme %s: neutral: %w", s.Name, err)
	}
	if s.Variant == "" {
		s.Variant = TonalSpot
	}
	variant, ok := variants[s.Variant]
	if !ok {
		return Theme{}, fmt.Errorf("theme %s: unknown variant %q", s.Name, s.Variant)
	}
	var failures []Failure
	for _, level := range contrastLevels {
		t := Theme{
			Spec:     s,
			Mode:     m,
			Contrast: level,
			Colors:   colors(seed, accent, neutral, variant, m, level),
		}
		failures = Check(t)
		if len(failures) == 0 {
			return t, nil
		}
	}
	msgs := make([]string, len(failures))
	for i, f := range failures {
		msgs[i] = f.String()
	}
	return Theme{}, fmt.Errorf(
		"theme %s (%s): contrast fails at every level: %s",
		s.Name,
		m,
		strings.Join(msgs, "; "),
	)
}

// BuildAll builds every Spec in one mode. It returns every error, not only
// the first.
func BuildAll(specs []Spec, m Mode) ([]Theme, error) {
	themes := make([]Theme, 0, len(specs))
	seen := map[string]bool{}
	var errs []error
	for _, s := range specs {
		if seen[s.Name] {
			errs = append(errs, fmt.Errorf("theme %s: duplicate name", s.Name))
			continue
		}
		seen[s.Name] = true
		t, err := Build(s, m)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		themes = append(themes, t)
	}
	return themes, errors.Join(errs...)
}

func colors(
	seed color.ARGB,
	accent, neutral *color.ARGB,
	v dynamic.Variant,
	m Mode,
	level float64,
) map[Role]string {
	// The palettes are in Material's order: primary, secondary, tertiary,
	// neutral, neutral variant. A nil palette comes from the seed.
	opt := make([]*palettes.TonalPalette, 5)
	if accent != nil {
		opt[2] = palettes.NewFromARGB(*accent)
	}
	if neutral != nil {
		h := neutral.ToHct()
		c := min(h.Chroma, NeutralChromaMax)
		opt[3] = palettes.FromHueAndChroma(h.Hue, c)
		opt[4] = palettes.FromHueAndChroma(h.Hue, c+4)
	}
	scheme := dynamic.NewDynamicScheme(
		seed.ToHct(), v, level, m == Dark,
		dynamic.PlatformPhone, dynamic.Version2021, opt...,
	)
	all := scheme.ToColorMap()
	out := make(map[Role]string, len(Roles))
	for _, r := range Roles {
		out[r] = hex(all[r.material()].GetArgb(scheme))
	}
	return out
}

func parseHex(s string) (color.ARGB, error) {
	if !regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(s) {
		return 0, fmt.Errorf("%q is not a #rrggbb color", s)
	}
	var c color.ARGB
	if err := c.UnmarshalText([]byte(s)); err != nil {
		return 0, fmt.Errorf("%q: %w", s, err)
	}
	return c, nil
}

// parseOptionalHex parses a color that a Spec may leave empty. An empty
// string gives a nil color.
func parseOptionalHex(s string) (*color.ARGB, error) {
	var out *color.ARGB
	if s != "" {
		c, err := parseHex(s)
		if err != nil {
			return out, err
		}
		out = &c
	}
	return out, nil
}

func hex(c color.ARGB) string {
	_, r, g, b := c.Components()
	return fmt.Sprintf("#%02x%02x%02x", r, g, b)
}
