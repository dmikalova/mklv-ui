package preview

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/math/f64"
)

type drawImage = draw.Image

// fanShape places a fan of cards: the center of the middle card, the card
// height, the distance between two card centers and the turn of each card
// from the next one, in degrees.
type fanShape struct {
	cx, cy, h, step, turn float64
}

// fan draws the cards in a fan, the outer cards first, so the middle card is
// on top. Each card casts a soft shadow on the cards under it.
func fan(dst *image.RGBA, cards []image.Image, s fanShape) {
	n := len(cards)

	for _, i := range fanOrder(n) {
		img := cards[i]
		if img == nil {
			continue
		}

		t := 0.0
		if n > 1 {
			t = float64(i) - float64(n-1)/2
		}

		x := s.cx + t*s.step
		y := s.cy + math.Abs((t)*(t))*s.h*0.03 + math.Abs(t)*s.h*0.02
		deg := t * s.turn
		card(dst, img, x, y, s.h, deg)
	}
}

// fanOrder returns the card indexes from the outside in.
func fanOrder(n int) []int {
	out := make([]int, 0, n)

	for lo, hi := 0, n-1; lo <= hi; lo, hi = lo+1, hi-1 {
		out = append(out, lo)
		if hi != lo {
			out = append(out, hi)
		}
	}

	return out
}

// card draws img h pixels high with its center at x, y, turned by deg
// degrees, over a soft shadow.
func card(dst *image.RGBA, img image.Image, x, y, h, deg float64) {
	b := img.Bounds()
	scale := h / float64(b.Dy())
	off := h * 0.035

	softShadow(dst, h*0.045, func(mask *image.Alpha) {
		shape := image.NewUniform(color.Alpha{A: 0xc8})
		draw.BiLinear.Transform(mask, turn(b, scale, deg, x, y+off), shape, b, draw.Over, nil)
	})

	draw.CatmullRom.Transform(dst, turn(b, scale, deg, x, y), img, b, draw.Over, nil)
}

// turn maps the rectangle b, scaled and turned by deg degrees about its
// center, onto the center x, y.
func turn(b image.Rectangle, scale, deg, x, y float64) f64.Aff3 {
	rad := deg * math.Pi / 180
	sin, cos := math.Sin(rad), math.Cos(rad)
	hw := float64(b.Dx())/2 + float64(b.Min.X)
	hh := float64(b.Dy())/2 + float64(b.Min.Y)
	a, bb := scale*cos, -scale*sin
	c, d := scale*sin, scale*cos

	return f64.Aff3{a, bb, x - (a*hw + bb*hh), c, d, y - (c*hw + d*hh)}
}

// softShadow draws a shape into a mask, blurs it by radius pixels and lays
// it on dst in black.
func softShadow(dst *image.RGBA, radius float64, shape func(*image.Alpha)) {
	mask := image.NewAlpha(dst.Bounds())
	shape(mask)
	blur(mask, max(1, int(radius)))
	draw.DrawMask(dst, dst.Bounds(), image.NewUniform(color.RGBA{0, 0, 0, 0xff}),
		image.Point{}, mask, dst.Bounds().Min, draw.Over)
}

// blur blurs the mask with three box blurs, close to a Gaussian blur. It
// works only in the box that has pixels.
func blur(m *image.Alpha, r int) {
	box := used(m).Inset(-3 * r).Intersect(m.Bounds())
	if box.Empty() {
		return
	}

	for range 3 {
		boxBlur(m, box, r, true)
		boxBlur(m, box, r, false)
	}
}

// used returns the box of the pixels of m that are not clear.
func used(m *image.Alpha) image.Rectangle {
	b := m.Bounds()
	out := image.Rectangle{}

	for y := b.Min.Y; y < b.Max.Y; y++ {
		row := m.Pix[m.PixOffset(b.Min.X, y):m.PixOffset(b.Max.X, y)]
		for i, a := range row {
			if a != 0 {
				out = out.Union(image.Rect(b.Min.X+i, y, b.Min.X+i+1, y+1))
			}
		}
	}

	return out
}

// boxBlur blurs one direction of the box of m with a running sum.
func boxBlur(m *image.Alpha, box image.Rectangle, r int, horizontal bool) {
	outer, inner := box.Dy(), box.Dx()
	if !horizontal {
		outer, inner = inner, outer
	}

	at := func(o, i int) *uint8 {
		if horizontal {
			return &m.Pix[m.PixOffset(box.Min.X+i, box.Min.Y+o)]
		}

		return &m.Pix[m.PixOffset(box.Min.X+o, box.Min.Y+i)]
	}

	line := make([]int, inner)
	size := 2*r + 1

	for o := range outer {
		for i := range inner {
			line[i] = int(*at(o, i))
		}

		sum := 0
		for i := -r; i <= r; i++ {
			sum += line[clamp(i, inner)]
		}

		for i := range inner {
			*at(o, i) = uint8(sum / size)
			sum += line[clamp(i+r+1, inner)] - line[clamp(i-r, inner)]
		}
	}
}

func clamp(i, n int) int { return min(max(i, 0), n-1) }
