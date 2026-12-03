package theme

import (
	"cmp"
	"errors"
	"fmt"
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
	all = swatches(pixels(nil, img, img.Bounds()), clusters)
	if all == nil {
		return nil, nil
	}
	return all, Families(all)
}

// pixels appends the opaque pixels of the rectangle r of img to px. It skips
// pixels that are mostly transparent.
func pixels(px []color.ARGB, img image.Image, r image.Rectangle) []color.ARGB {
	r = r.Intersect(img.Bounds())
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			c := color.ARGBFromInterface(img.At(x, y))
			if c.Alpha() < 0xc0 {
				continue
			}
			px = append(px, c|0xff000000)
		}
	}
	return px
}

// swatches quantizes the pixels and returns the clusters, most common first.
func swatches(px []color.ARGB, clusters int) []Swatch {
	if len(px) == 0 {
		return nil
	}
	q := quantize(px, clusters)
	swatch := func(c color.ARGB) Swatch {
		h := c.ToHct()
		return Swatch{hex(c), float64(q[c]) / float64(len(px)), h.Hue, h.Chroma, h.Tone}
	}
	all := make([]Swatch, 0, len(q))
	for c := range q {
		all = append(all, swatch(c))
	}
	sort.Slice(all, func(i, j int) bool {
		if c := cmp.Compare(all[j].Share, all[i].Share); c != 0 {
			return c < 0
		}
		return all[i].Color < all[j].Color
	})
	return all
}

// Region is a box in an image, as fractions of the image's width and height:
// x0, y0, x1, y1. [0, 0, 1, 1] is the whole image. A region in fractions
// fits every size of the same layout, such as card scans at two
// resolutions.
type Region [4]float64

// Rect returns the region's pixels in the bounds b.
func (r Region) Rect(b image.Rectangle) image.Rectangle {
	at := func(f float64, lo, size int) int { return lo + int(math.Round(f*float64(size))) }
	return image.Rect(
		at(r[0], b.Min.X, b.Dx()), at(r[1], b.Min.Y, b.Dy()),
		at(r[2], b.Min.X, b.Dx()), at(r[3], b.Min.Y, b.Dy()),
	)
}

func (r Region) valid() bool {
	for _, f := range r {
		if f < 0 || f > 1 {
			return false
		}
	}
	return r[0] < r[2] && r[1] < r[3]
}

// Method is how Sample chooses one color from a region's clusters.
type Method string

// The methods.
const (
	// Vivid picks the Seed of the heaviest hue family (see Families): the
	// large, colorful part. White text, gray edges and dark shading do not
	// count. If the region has no hue family, it works like Common. Use it
	// for a colorful area with text on it, such as a title banner.
	Vivid Method = "vivid"
	// Common picks the cluster with the most pixels, gray or not. Use it for
	// a patch that one color fills, gray or pale ones too, such as a gray
	// band or the background of a text box.
	Common Method = "common"
)

// The number of clusters that Sample splits a region into. Common uses few
// clusters, so a gradient stays one cluster: the color, its edges, and a
// little text. Vivid uses more, so text and shading split from the color.
const (
	commonClusters = 3
	vividClusters  = 8
)

// Sample returns one color of the same region in a set of images. Use it to
// read a color that the images share at one place, such as the title banner
// of a card frame.
//
//  1. For each image, it splits the region's pixels into clusters and
//     chooses one cluster with the Method. The color is the average of the
//     cluster's pixels, not one pixel.
//  2. Of those colors, one per image, it returns the medoid: the color with
//     the least total distance, in Lab, to the others. So if most images
//     agree, an image with another look does not change the result. Give it
//     three images or more.
func Sample(imgs []image.Image, r Region, m Method) (Swatch, error) {
	if !r.valid() {
		return Swatch{}, fmt.Errorf("bad region %v", r)
	}
	n := commonClusters
	switch m {
	case Common:
	case Vivid:
		n = vividClusters
	default:
		return Swatch{}, fmt.Errorf("unknown sample method %q", m)
	}
	var each []Swatch
	for _, img := range imgs {
		all := swatches(pixels(nil, img, r.Rect(img.Bounds())), n)
		if len(all) == 0 {
			return Swatch{}, fmt.Errorf("region %v has no opaque pixels", r)
		}
		s := all[0]
		if m == Vivid {
			if fs := Families(all); len(fs) > 0 {
				s = fs[0].Seed
			}
		}
		each = append(each, s)
	}
	if len(each) == 0 {
		return Swatch{}, errors.New("no images")
	}
	return medoid(each), nil
}

// medoid returns the swatch with the least total Lab distance to the others.
// A tie goes to the first one.
func medoid(ss []Swatch) Swatch {
	labs := make([]color.Lab, len(ss))
	for i, s := range ss {
		c, _ := parseHex(s.Color)
		labs[i] = c.ToLab()
	}
	best, bestSum := 0, math.Inf(1)
	for i := range labs {
		sum := 0.0
		for j := range labs {
			sum += math.Sqrt(labDistance(labs[i], labs[j]))
		}
		if sum < bestSum {
			best, bestSum = i, sum
		}
	}
	return ss[best]
}

// labDistance is the squared distance of two colors in Lab.
func labDistance(a, b color.Lab) float64 {
	return (a.L-b.L)*(a.L-b.L) + (a.A-b.A)*(a.A-b.A) + (a.B-b.B)*(a.B-b.B)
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
				d := labDistance(l, cl)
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
