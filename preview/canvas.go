package preview

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// Art draws the picture of an image into box: at the right of a wide image,
// or at the top of a square one. A Spec with Art draws it in place of the
// fan of Cards. Size the parts by c.Scale, so the art looks the same at any
// image size.
type Art func(c *Canvas, box image.Rectangle)

// Canvas is what an Art draws on: the image, the palette, the fonts and the
// scale. Its methods are the parts of a picture: cards, a grid, boxes, text,
// labels and arrows.
type Canvas struct {
	Dst     *image.RGBA
	Palette Palette
	// Scale is the pixels of one unit: 1 in a 1200×630 or a 600×600 image.
	Scale float64
	fonts faces
}

// Card draws img h pixels high with its center at x, y, turned by deg
// degrees, over a soft shadow.
func (c *Canvas) Card(img image.Image, x, y, h, deg float64) {
	card(c.Dst, img, x, y, h, deg)
}

// Fan draws the images in a fan in the middle of box, the middle one on
// top.
func (c *Canvas) Fan(imgs []image.Image, box image.Rectangle) {
	w := float64(box.Dx())
	fan(c.Dst, imgs, fanShape{
		cx:   float64(box.Min.X) + w/2,
		cy:   float64(box.Min.Y) + float64(box.Dy())*0.5,
		h:    float64(box.Dy()) * 0.84,
		step: w * spread(len(imgs), 0.19, 0.56),
		turn: spread(len(imgs), 8, 24),
	})
}

// Grid draws the images upright in rows of cols, as large as fits in box,
// and returns the cell of each image. A nil image leaves its cell empty.
// ratio is the width over the height of a cell, such as 5/7 for a card.
func (c *Canvas) Grid(
	imgs []image.Image,
	box image.Rectangle,
	cols int,
	ratio float64,
) []image.Rectangle {
	cells := GridCells(len(imgs), box, cols, ratio, 0.06)

	for i, img := range imgs {
		if img == nil {
			continue
		}

		r := cells[i]
		softShadow(c.Dst, float64(r.Dy())*0.04, func(m *image.Alpha) {
			draw.Draw(m, r.Add(image.Pt(0, r.Dy()/30)), image.NewUniform(color.Alpha{A: 0xb0}),
				image.Point{}, draw.Src)
		})
		draw.CatmullRom.Scale(c.Dst, r, img, img.Bounds(), draw.Over, nil)
	}

	return cells
}

// GridCells returns n cells in rows of cols, each ratio wide over high, as
// large as fits in box with gap (a share of a cell) between them, centered.
func GridCells(n int, box image.Rectangle, cols int, ratio, gap float64) []image.Rectangle {
	cols = max(cols, 1)
	rows := (n + cols - 1) / cols
	fw := float64(box.Dx()) / (float64(cols) + gap*float64(cols-1))
	fh := float64(box.Dy()) / (float64(rows) + gap*float64(rows-1))
	h := math.Min(fh, fw/ratio)
	w := h * ratio
	gw, gh := w*gap, h*gap
	totalW := float64(cols)*w + float64(cols-1)*gw
	totalH := float64(rows)*h + float64(rows-1)*gh
	x0 := float64(box.Min.X) + (float64(box.Dx())-totalW)/2
	y0 := float64(box.Min.Y) + (float64(box.Dy())-totalH)/2

	out := make([]image.Rectangle, n)
	for i := range n {
		x := x0 + float64(i%cols)*(w+gw)
		y := y0 + float64(i/cols)*(h+gh)
		out[i] = image.Rect(int(x), int(y), int(x+w), int(y+h))
	}

	return out
}

// Image draws img to fit in r, centered, with its aspect ratio.
func (c *Canvas) Image(img image.Image, r image.Rectangle) {
	b := img.Bounds()
	s := math.Min(float64(r.Dx())/float64(b.Dx()), float64(r.Dy())/float64(b.Dy()))
	w, h := int(float64(b.Dx())*s), int(float64(b.Dy())*s)
	x, y := r.Min.X+(r.Dx()-w)/2, r.Min.Y+(r.Dy()-h)/2
	draw.CatmullRom.Scale(c.Dst, image.Rect(x, y, x+w, y+h), img, b, draw.Over, nil)
}

// Box fills r with round corners of radius rad. A shadow above 0 casts a
// soft shadow that many units down.
func (c *Canvas) Box(r image.Rectangle, rad float64, fill color.RGBA, shadow float64) {
	if shadow > 0 {
		off := int(shadow * c.Scale)
		softShadow(c.Dst, shadow*c.Scale*1.5, func(m *image.Alpha) {
			roundRect(m, r.Add(image.Pt(0, off)), rad, color.RGBA{A: 0x90})
		})
	}

	roundRect(c.Dst, r, rad, fill)
}

// Outline draws the border of r with round corners, w pixels wide.
func (c *Canvas) Outline(r image.Rectangle, rad, w float64, ink color.RGBA) {
	ww := float32(w)
	// The ring is the outer shape less the inner one.
	outer := image.NewAlpha(image.Rect(0, 0, r.Dx(), r.Dy()))
	zo := vector.NewRasterizer(r.Dx(), r.Dy())
	roundPath(zo, 0, 0, float32(r.Dx()), float32(r.Dy()), float32(rad))
	zo.Draw(outer, outer.Bounds(), image.Opaque, image.Point{})

	inner := image.NewAlpha(outer.Bounds())
	zi := vector.NewRasterizer(r.Dx(), r.Dy())
	roundPath(zi, ww, ww, float32(r.Dx())-ww, float32(r.Dy())-ww, float32(math.Max(rad-w, 0)))
	zi.Draw(inner, inner.Bounds(), image.Opaque, image.Point{})

	for i := range outer.Pix {
		outer.Pix[i] = uint8(max(int(outer.Pix[i])-int(inner.Pix[i]), 0))
	}

	draw.DrawMask(c.Dst, r, image.NewUniform(ink), image.Point{}, outer, image.Point{}, draw.Over)
}

// TextStyle is the font and the size of a text.
type TextStyle struct {
	// Size is in units.
	Size float64
	// Title uses the title font, not the text font.
	Title bool
	Ink   color.RGBA
}

func (c *Canvas) face(st TextStyle) font.Face {
	var (
		f   font.Face
		err error
	)

	if st.Title {
		f, err = c.fonts.title(st.Size * c.Scale * c.fonts.titleScale)
	} else {
		f, err = c.fonts.text(st.Size * c.Scale)
	}

	if err != nil {
		return nil
	}

	return f
}

// TextWidth returns the width of s in the style, in pixels.
func (c *Canvas) TextWidth(s string, st TextStyle) int {
	f := c.face(st)
	if f == nil {
		return 0
	}

	return font.MeasureString(f, s).Ceil()
}

// Text draws s with its baseline at y. align is 0 for the left edge at x,
// 0.5 for the middle at x and 1 for the right edge at x.
func (c *Canvas) Text(s string, x, y, align float64, st TextStyle) {
	f := c.face(st)
	if f == nil {
		return
	}

	w := float64(font.MeasureString(f, s).Ceil())
	drawText(c.Dst, f, s, int(x-w*align), int(y), st.Ink)
}

// TextIn draws s in the middle of r, on up to lines lines. It makes the size
// smaller until the text fits.
func (c *Canvas) TextIn(s string, r image.Rectangle, lines int, st TextStyle) {
	for st.Size*c.Scale > 6 {
		f := c.face(st)
		if f == nil {
			return
		}

		ls := wrap(f, s, r.Dx(), 0)
		box := newTextBox(f, ls, 1.08)

		if (len(ls) <= lines && box.width() <= r.Dx()) || st.Size*c.Scale <= 7 {
			y := float64(r.Min.Y) + (float64(r.Dy())-box.height())/2 + box.ascent()
			for i, l := range ls {
				w := font.MeasureString(f, l).Ceil()
				drawText(
					c.Dst,
					f,
					l,
					r.Min.X+(r.Dx()-w)/2,
					int(y+float64(i)*box.lineHeight()),
					st.Ink,
				)
			}

			return
		}

		st.Size *= 0.92
	}
}

// PillWidth returns the width of the pill of s, in pixels.
func (c *Canvas) PillWidth(s string, st TextStyle) float64 {
	f := c.face(st)
	if f == nil {
		return 0
	}

	return float64(font.MeasureString(f, s).Ceil()) + 1.5*float64(f.Metrics().CapHeight.Ceil())
}

// Pill draws s in a box with round ends, with its left edge at x (align 0),
// its middle (0.5) or its right edge (1), and its middle at y. It returns
// the box.
func (c *Canvas) Pill(
	s string,
	x, y, align float64,
	st TextStyle,
	fill color.RGBA,
) image.Rectangle {
	f := c.face(st)
	if f == nil {
		return image.Rectangle{}
	}

	m := f.Metrics()
	capH := float64(m.CapHeight.Ceil())
	padX, padY := capH*0.75, capH*0.6
	w := float64(font.MeasureString(f, s).Ceil()) + 2*padX
	h := capH + 2*padY
	x0 := x - w*align
	r := image.Rect(int(x0), int(y-h/2), int(x0+w), int(y+h/2))
	c.Box(r, h/2, fill, 3)
	drawText(c.Dst, f, s, int(x0+padX), int(y+capH/2), st.Ink)

	return r
}

// Line draws a line w pixels wide from x0, y0 to x1, y1.
func (c *Canvas) Line(x0, y0, x1, y1, w float64, ink color.RGBA) {
	b := c.Dst.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	dx, dy := x1-x0, y1-y0
	l := math.Hypot(dx, dy)

	if l == 0 {
		return
	}

	nx, ny := -dy/l*w/2, dx/l*w/2
	z.MoveTo(float32(x0+nx), float32(y0+ny))
	z.LineTo(float32(x1+nx), float32(y1+ny))
	z.LineTo(float32(x1-nx), float32(y1-ny))
	z.LineTo(float32(x0-nx), float32(y0-ny))
	z.ClosePath()
	z.Draw(c.Dst, b, image.NewUniform(ink), image.Point{})
}

// Dot draws a filled circle of radius r at x, y.
func (c *Canvas) Dot(x, y, r float64, ink color.RGBA) {
	roundRect(c.Dst, image.Rect(int(x-r), int(y-r), int(x+r), int(y+r)), r, ink)
}

// Arrow draws a line from x0, y0 to x1, y1 with a head at x1, y1.
func (c *Canvas) Arrow(x0, y0, x1, y1, w float64, ink color.RGBA) {
	dx, dy := x1-x0, y1-y0
	l := math.Hypot(dx, dy)

	if l == 0 {
		return
	}

	ux, uy := dx/l, dy/l
	head := w * 3.2
	bx, by := x1-ux*head, y1-uy*head
	c.Line(x0, y0, bx, by, w, ink)

	b := c.Dst.Bounds()
	z := vector.NewRasterizer(b.Dx(), b.Dy())
	z.MoveTo(float32(x1), float32(y1))
	z.LineTo(float32(bx-uy*head*0.7), float32(by+ux*head*0.7))
	z.LineTo(float32(bx+uy*head*0.7), float32(by-ux*head*0.7))
	z.ClosePath()
	z.Draw(c.Dst, b, image.NewUniform(ink), image.Point{})
}

// Label draws a pill with s at x, y (align as in Pill), and a line from the
// pill to a dot at the pin px, py: a callout to a part of a picture.
func (c *Canvas) Label(s string, x, y, align, px, py float64, st TextStyle, fill color.RGBA) {
	c.Line(x, y, px, py, 2.5*c.Scale, fill)
	c.Dot(px, py, 5*c.Scale, fill)
	c.Dot(px, py, 2.2*c.Scale, st.Ink)
	c.Pill(s, x, y, align, st, fill)
}
