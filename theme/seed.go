package theme

import (
	"cmp"
	"image"
	"math"
	"sort"

	"github.com/Nadim147c/material/v3/color"
	"github.com/Nadim147c/material/v3/quantizer"
)

// Swatch is one color cluster of an image.
type Swatch struct {
	// Color is the cluster's center, as #rrggbb.
	Color string
	// Share is the cluster's part of the image's opaque pixels, from 0 to 1.
	Share float64
	// Hue, Chroma and Tone are the color in Material's HCT color space.
	Hue, Chroma, Tone float64
}

// Seeds reads an image and returns its color clusters, most common first,
// and its hue families, heaviest first (see Families). It skips pixels that
// are mostly transparent, so an icon's background does not count.
func Seeds(img image.Image, clusters int) (all []Swatch, families []Family) {
	b := img.Bounds()
	px := make([]color.ARGB, 0, b.Dx()*b.Dy())
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := color.ARGBFromInterface(img.At(x, y))
			if c.Alpha() < 0xc0 {
				continue
			}
			px = append(px, c|0xff000000)
		}
	}
	if len(px) == 0 {
		return nil, nil
	}
	q := quantize(px, clusters)
	swatch := func(c color.ARGB) Swatch {
		h := c.ToHct()
		return Swatch{hex(c), float64(q[c]) / float64(len(px)), h.Hue, h.Chroma, h.Tone}
	}
	for c := range q {
		all = append(all, swatch(c))
	}
	sort.Slice(all, func(i, j int) bool {
		if c := cmp.Compare(all[j].Share, all[i].Share); c != 0 {
			return c < 0
		}
		return all[i].Color < all[j].Color
	})
	return all, Families(all)
}

// FamilyMinChroma is the lowest chroma that a cluster needs to join a hue
// family. Clusters below it are grays, outlines and shadows.
const FamilyMinChroma = 15.0

// familyWidth is the largest hue distance, in degrees, from a family's first
// cluster to another cluster of the family.
const familyWidth = 25.0

// Family is a group of clusters with near hues.
type Family struct {
	// Seed is the family's cluster with the most weight.
	Seed Swatch
	// Weight is the sum of share × chroma over the family's clusters, so a
	// large, colorful area weighs the most.
	Weight float64
	// Swatches are the family's clusters, heaviest first.
	Swatches []Swatch
}

// Families groups the clusters into hue families, heaviest first. It starts
// a family at the heaviest cluster that has no family yet, and adds every
// other such cluster within familyWidth degrees of hue. A theme's seed is
// the first family's Seed, and a good accent is the second family's Seed.
//
// Material's score.Score ranks seeds for a photo. On a flat icon it can rank
// a small, dark cluster first, so Families ranks by share × chroma instead.
func Families(all []Swatch) []Family {
	var cs []Swatch
	for _, s := range all {
		if s.Chroma >= FamilyMinChroma {
			cs = append(cs, s)
		}
	}
	weight := func(s Swatch) float64 { return s.Share * s.Chroma }
	sort.SliceStable(cs, func(i, j int) bool { return weight(cs[i]) > weight(cs[j]) })
	used := make([]bool, len(cs))
	var out []Family
	for i, s := range cs {
		if used[i] {
			continue
		}
		f := Family{Seed: s}
		for j := i; j < len(cs); j++ {
			if !used[j] && hueDistance(s.Hue, cs[j].Hue) <= familyWidth {
				used[j] = true
				f.Swatches = append(f.Swatches, cs[j])
				f.Weight += weight(cs[j])
			}
		}
		out = append(out, f)
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Weight > out[j].Weight })
	return out
}

// AccentMinRatio is the lowest weight, as a part of the first family's
// weight, that the second family needs to give a theme its accent.
const AccentMinRatio = 0.2

// Pick chooses a seed and an accent from hue families, heaviest first. The
// seed is the first family's Seed. The accent is the second family's Seed,
// or empty if that family weighs less than AccentMinRatio of the first. Both
// are empty if there are no families.
func Pick(families []Family) (seed, accent string) {
	if len(families) == 0 {
		return "", ""
	}
	seed = families[0].Seed.Color
	if len(families) > 1 && families[1].Weight >= AccentMinRatio*families[0].Weight {
		accent = families[1].Seed.Color
	}
	return seed, accent
}

func hueDistance(a, b float64) float64 {
	d := math.Abs(a - b)
	return min(d, 360-d)
}

// quantize finds the cluster centers with Material's Wu quantizer, then
// counts each pixel for its nearest center in Lab.
//
// It does not use QuantizeCelebi: in material v3.1.2 its k-means step can
// fold a large cluster into another one. On the Untamed house symbol, a
// quarter of the pixels are green, and at 16 clusters QuantizeCelebi gives
// one brown cluster 94% of the pixels.
func quantize(px []color.ARGB, clusters int) map[color.ARGB]int {
	centers := quantizer.QuantizeWu(px, clusters)
	labs := make([]color.Lab, len(centers))
	for i, c := range centers {
		labs[i] = c.ToLab()
	}
	nearest := map[color.ARGB]color.ARGB{}
	out := make(map[color.ARGB]int, len(centers))
	for _, p := range px {
		c, ok := nearest[p]
		if !ok {
			l := p.ToLab()
			best := math.Inf(1)
			for i, cl := range labs {
				d := (l.L-cl.L)*(l.L-cl.L) + (l.A-cl.A)*(l.A-cl.A) + (l.B-cl.B)*(l.B-cl.B)
				if d < best {
					best, c = d, centers[i]
				}
			}
			nearest[p] = c
		}
		out[c]++
	}
	return out
}
