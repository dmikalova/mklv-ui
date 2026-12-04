package preview

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
)

// The wide layout, in pixels of a 630 pixel high image.
const (
	wideMargin   = 72.0
	wideTitle    = 100.0
	wideSubtitle = 36.0
	wideFooter   = 26.0
	wideTile     = 50.0
	wideLogo     = 92.0
)

// renderWide draws the text at the left and the fan of cards at the right.
func renderWide(dst *image.RGBA, s Spec, f faces) error {
	b := dst.Bounds()
	k := float64(b.Dy()) / float64(OG.H)
	margin := wideMargin * k

	textW := float64(b.Dx()) - 2*margin
	if len(s.Cards) > 0 {
		textW = float64(b.Dx())*0.47 - margin
		fan(dst, s.Cards, fanShape{
			cx: float64(b.Dx()) * 0.76,
			cy: float64(b.Dy()) * 0.53,
			h:  float64(b.Dy()) * 0.72,
			step: float64(
				b.Dx(),
			) * spread(
				len(s.Cards),
				0.085,
				0.26,
			),
			turn: spread(len(s.Cards), 8, 24),
		})
	}

	blk, err := wideBlock(s, f, k, int(textW))
	if err != nil {
		return err
	}

	// The block is in the middle of the space above the footer.
	footerH := 0.0
	if s.Footer != "" {
		footerH = 70 * k
	}

	y := (float64(b.Dy())-footerH-blk.height)/2 + footerH*0.25
	blk.draw(dst, s, int(margin), y)

	if s.Footer != "" {
		face, err := f.text(wideFooter * k)
		if err != nil {
			return err
		}

		drawText(dst, face, s.Footer, int(margin), int(float64(b.Dy())-46*k), s.Palette.Muted)
	}

	return nil
}

// block is the text column of a wide image, measured before it is drawn.
type block struct {
	k        float64
	logo     image.Rectangle
	title    textBox
	subtitle textBox
	tiles    tileRow
	height   float64
}

func wideBlock(s Spec, f faces, k float64, width int) (block, error) {
	blk := block{k: k}

	if s.Logo != nil {
		h := int(wideLogo * k)
		w := h * s.Logo.Bounds().Dx() / max(s.Logo.Bounds().Dy(), 1)
		blk.logo = image.Rect(0, 0, w, h)
		blk.height += float64(h) + 26*k
	}

	title, err := fitText(f, s.Title, wideTitle*k*f.titleScale, width, 1)
	if err != nil {
		return blk, err
	}

	blk.title = title
	blk.height += title.height()

	if s.Subtitle != "" {
		face, err := f.text(wideSubtitle * k)
		if err != nil {
			return blk, err
		}

		blk.subtitle = newTextBox(face, wrap(face, s.Subtitle, width, 3), 1.28)
		blk.height += 22*k + blk.subtitle.height()
	}

	if len(s.Tiles) > 0 {
		row, err := newTileRow(f, s.Tiles, wideTile*k, width)
		if err != nil {
			return blk, err
		}

		blk.tiles = row
		blk.height += 34*k + row.size
	}

	return blk, nil
}

// draw draws the block with its top left corner at x, y.
func (blk block) draw(dst *image.RGBA, s Spec, x int, y float64) {
	k := blk.k

	if s.Logo != nil {
		r := blk.logo.Add(image.Pt(x-int(4*k), int(y)))
		draw.CatmullRom.Scale(dst, r, s.Logo, s.Logo.Bounds(), draw.Over, nil)
		y += float64(r.Dy()) + 26*k
	}

	y = blk.title.draw(dst, x, y, s.Palette.Title, 6*k)

	if len(blk.subtitle.lines) > 0 {
		y = blk.subtitle.draw(dst, x, y+22*k, s.Palette.Text, 0)
	}

	if len(s.Tiles) > 0 {
		blk.tiles.draw(dst, x, int(y+34*k))
	}
}

// The square layout, in pixels of a 600 pixel wide image.
const (
	squareTitle  = 76.0
	squareMargin = 36.0
)

// renderSquare draws the fan of cards at the top and the title under it.
func renderSquare(dst *image.RGBA, s Spec, f faces) error {
	b := dst.Bounds()
	k := float64(b.Dx()) / float64(Square.W)

	if len(s.Cards) > 0 {
		fan(dst, s.Cards, fanShape{
			cx: float64(b.Dx()) * 0.5,
			cy: float64(b.Dy()) * 0.41,
			h:  float64(b.Dy()) * 0.6,
			step: float64(
				b.Dx(),
			) * spread(
				len(s.Cards),
				0.16,
				0.44,
			),
			turn: spread(len(s.Cards), 9, 26),
		})
	}

	// A scrim at the bottom keeps the title clear of the cards.
	scrim(dst, s.Palette.Bottom, float64(b.Dy())*0.58)

	title, err := fitText(f, s.Title, squareTitle*k*f.titleScale, b.Dx()-int(2*squareMargin*k), 1)
	if err != nil {
		return err
	}

	y := float64(b.Dy()) - 40*k - title.height()
	x := (b.Dx() - title.width()) / 2
	title.draw(dst, x, y, s.Palette.Title, 5*k)

	return nil
}

// scrim fades dst into c from the top y down to the bottom.
func scrim(dst *image.RGBA, c color.RGBA, top float64) {
	b := dst.Bounds()

	for y := int(top); y < b.Max.Y; y++ {
		t := (float64(y) - top) / (float64(b.Max.Y) - top)
		t = math.Min(1, t*1.25)
		t = t * t * (3 - 2*t)

		for x := b.Min.X; x < b.Max.X; x++ {
			dst.SetRGBA(x, y, mix(dst.RGBAAt(x, y), c, t*0.92))
		}
	}
}

// spread returns the step between two of n cards in a fan: at most one, and
// at most all over n-1 steps, so a fan of many cards stays as wide as a fan
// of a few.
func spread(n int, one, all float64) float64 {
	if n < 2 {
		return one
	}

	return math.Min(one, all/float64(n-1))
}
