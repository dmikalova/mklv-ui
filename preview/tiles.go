package preview

import (
	"image"
	"image/color"

	"golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/vector"
)

// tileRow is a row of tiles, measured before it is drawn.
type tileRow struct {
	tiles []Tile
	face  font.Face
	size  float64
	gap   float64
}

// newTileRow makes the tiles size pixels square, smaller if the row does not
// fit in width pixels.
func newTileRow(f faces, tiles []Tile, size float64, width int) (tileRow, error) {
	gap := size * 0.14
	n := float64(len(tiles))

	if full := n*size + (n-1)*gap; full > float64(width) {
		size *= float64(width) / full
		gap = size * 0.14
	}

	face, err := f.text(size * 0.5)
	if err != nil {
		return tileRow{}, err
	}

	return tileRow{tiles: tiles, face: face, size: size, gap: gap}, nil
}

// draw draws the row with its top left corner at x, y.
func (r tileRow) draw(dst *image.RGBA, x, y int) {
	for i, t := range r.tiles {
		left := float64(x) + float64(i)*(r.size+r.gap)
		box := image.Rect(int(left), y, int(left+r.size), y+int(r.size))
		roundRect(dst, box, r.size*0.14, t.Fill)

		w := font.MeasureString(r.face, t.Text).Ceil()
		capH := r.face.Metrics().CapHeight.Ceil()
		drawText(dst, r.face, t.Text, box.Min.X+(box.Dx()-w)/2, box.Min.Y+(box.Dy()+capH)/2, t.Ink)
	}
}

// roundRect fills a box with round corners of radius rad.
func roundRect(dst draw.Image, box image.Rectangle, rad float64, c color.Color) {
	if box.Empty() {
		return
	}

	// The shape goes to a mask first: the rasterizer must not draw past the
	// edge of dst, and a box can reach past it.
	z := vector.NewRasterizer(box.Dx(), box.Dy())
	roundPath(z, 0, 0, float32(box.Dx()), float32(box.Dy()), float32(rad))

	mask := image.NewAlpha(image.Rect(0, 0, box.Dx(), box.Dy()))
	z.Draw(mask, mask.Bounds(), image.Opaque, image.Point{})
	draw.DrawMask(dst, box, image.NewUniform(c), image.Point{}, mask, image.Point{}, draw.Over)
}

// roundPath adds a box from x0, y0 to x1, y1 with round corners of radius q
// to z.
func roundPath(z *vector.Rasterizer, x0, y0, x1, y1, q float32) {
	q = min(q, (x1-x0)/2, (y1-y0)/2)
	// k places the control points of a cubic curve close to a quarter
	// circle.
	k := q * 0.4477

	z.MoveTo(x0+q, y0)
	z.LineTo(x1-q, y0)
	z.CubeTo(x1-k, y0, x1, y0+k, x1, y0+q)
	z.LineTo(x1, y1-q)
	z.CubeTo(x1, y1-k, x1-k, y1, x1-q, y1)
	z.LineTo(x0+q, y1)
	z.CubeTo(x0+k, y1, x0, y1-k, x0, y1-q)
	z.LineTo(x0, y0+q)
	z.CubeTo(x0, y0+k, x0+k, y0, x0+q, y0)
	z.ClosePath()
}
