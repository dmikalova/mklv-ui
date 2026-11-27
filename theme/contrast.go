package theme

import (
	"fmt"
	"math"
	"strconv"
)

// The WCAG 2 contrast minimums.
const (
	// TextMin is the minimum for body text (WCAG 1.4.3, level AA).
	TextMin = 4.5
	// UIMin is the minimum for borders and icons that a reader must see to
	// use a control (WCAG 1.4.11, level AA).
	UIMin = 3.0
)

// Pair is a foreground role on a background role, with the minimum contrast
// ratio between them.
type Pair struct {
	Fg, Bg Role
	Min    float64
}

// surfaces are the roles that a page puts text on.
var surfaces = []Role{
	Surface, SurfaceDim, SurfaceBright,
	SurfaceContainerLowest, SurfaceContainerLow, SurfaceContainer,
	SurfaceContainerHigh, SurfaceContainerHighest,
}

// Pairs lists every pair that Check tests. Text roles must pass TextMin on
// every surface, and so must the accent roles, because a page uses them for
// links and headings. Outline must pass UIMin on every surface. Every on-X
// role must pass TextMin on X.
var Pairs = func() []Pair {
	var ps []Pair
	for _, bg := range surfaces {
		for _, fg := range []Role{OnSurface, OnSurfaceVariant, Primary, Secondary, Tertiary, Error} {
			ps = append(ps, Pair{fg, bg, TextMin})
		}
		ps = append(ps, Pair{Outline, bg, UIMin})
	}
	for _, p := range [][2]Role{
		{OnPrimary, Primary}, {OnPrimaryContainer, PrimaryContainer},
		{OnSecondary, Secondary}, {OnSecondaryContainer, SecondaryContainer},
		{OnTertiary, Tertiary}, {OnTertiaryContainer, TertiaryContainer},
		{OnError, Error}, {OnErrorContainer, ErrorContainer},
		{InverseOnSurface, InverseSurface}, {InversePrimary, InverseSurface},
	} {
		ps = append(ps, Pair{p[0], p[1], TextMin})
	}
	return ps
}()

// Failure is a pair whose contrast is below its minimum.
type Failure struct {
	Pair
	Ratio float64
}

func (f Failure) String() string {
	return fmt.Sprintf("%s on %s is %.2f:1, below %.1f:1", f.Fg, f.Bg, f.Ratio, f.Min)
}

// Check tests every pair in Pairs and returns the pairs that fail.
func Check(t Theme) []Failure {
	var out []Failure
	for _, p := range Pairs {
		r := Ratio(t.Colors[p.Fg], t.Colors[p.Bg])
		if r < p.Min {
			out = append(out, Failure{p, r})
		}
	}
	return out
}

// Ratio is the WCAG 2 contrast ratio of two #rrggbb colors, from 1 to 21. It
// returns 0 if a color is not valid.
func Ratio(a, b string) float64 {
	la, okA := luminance(a)
	lb, okB := luminance(b)
	if !okA || !okB {
		return 0
	}
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// luminance is the WCAG 2 relative luminance of a #rrggbb color.
func luminance(c string) (float64, bool) {
	if len(c) != 7 || c[0] != '#' {
		return 0, false
	}
	v, err := strconv.ParseUint(c[1:], 16, 32)
	if err != nil {
		return 0, false
	}
	lin := func(x uint64) float64 {
		s := float64(x) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	r, g, b := lin(v>>16&0xff), lin(v>>8&0xff), lin(v&0xff)
	return 0.2126*r + 0.7152*g + 0.0722*b, true
}
