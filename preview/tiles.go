package preview

import (
	"image"
	"image/color"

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
func roundRect(dst *image.RGBA, box image.Rectangle, rad float64, c color.RGBA) {
	z := vector.NewRasterizer(box.Dx(), box.Dy())
	w, h := float32(box.Dx()), float32(box.Dy())
	q := float32(rad)
	// k places the control points of a cubic curve close to a quarter
	// circle.
	k := q * 0.4477

	z.MoveTo(q, 0)
	z.LineTo(w-q, 0)
	z.CubeTo(w-k, 0, w, k, w, q)
	z.LineTo(w, h-q)
	z.CubeTo(w, h-k, w-k, h, w-q, h)
	z.LineTo(q, h)
	z.CubeTo(k, h, 0, h-k, 0, h-q)
	z.LineTo(0, q)
	z.CubeTo(0, k, k, 0, q, 0)
	z.ClosePath()
	z.Draw(dst, box, image.NewUniform(c), image.Point{})
}
