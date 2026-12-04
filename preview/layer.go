package preview

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
)

// RenderLayer draws only the picture of s at size, on a clear background:
// no background, no glow and no text. A page lays it over its own theme
// colors, so the picture follows the theme of the reader. Split turns it
// into the two files that a page needs.
func RenderLayer(s Spec, size Size) (*image.RGBA, error) {
	f, err := s.Fonts.load()
	if err != nil {
		return nil, err
	}

	dst := image.NewRGBA(image.Rect(0, 0, size.W, size.H))
	b := dst.Bounds()

	if size.wide() {
		drawArt(dst, s, f, float64(b.Dy())/float64(OG.H), wideArtBox(b))
	} else {
		drawArt(dst, s, f, float64(b.Dx())/float64(Square.W), squareArtBox(b))
	}

	return dst, nil
}

// Split turns a layer into a JPEG of its colors and a PNG of its alpha. A
// page shows the JPEG with the PNG as its CSS mask: a JPEG cannot hold an
// alpha, and the alpha alone packs small in a PNG. The JPEG is at most
// limit bytes.
func Split(layer *image.RGBA, limit int) (jpg, mask []byte, err error) {
	b := layer.Bounds()
	colors := image.NewRGBA(b)
	alpha := image.NewNRGBA(b)

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			c := layer.RGBAAt(x, y)
			alpha.SetNRGBA(x, y, color.NRGBA{A: c.A})

			if c.A == 0 {
				colors.SetRGBA(x, y, color.RGBA{A: 0xff})

				continue
			}

			// The layer is premultiplied. The JPEG keeps the full color.
			un := func(v uint8) uint8 { return uint8(min(255, int(v)*255/int(c.A))) }
			colors.SetRGBA(x, y, color.RGBA{un(c.R), un(c.G), un(c.B), 0xff})
		}
	}

	jpg, err = JPEG(colors, limit)
	if err != nil {
		return nil, nil, err
	}

	var buf bytes.Buffer

	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, alpha); err != nil {
		return nil, nil, err
	}

	return jpg, buf.Bytes(), nil
}
