// Package preview draws the preview images of a site: the link preview
// (Open Graph, 1200×630) that Discord, Slack and iMessage show, and a square
// tile for an index page.
//
// A Spec holds the text, the colors, the fonts and the images. Render draws
// it at a Size. A wide size puts the text at the left and the images at the
// right. A square size puts the images at the top and the title under them.
// The result depends only on the Spec and the Size, so a site can draw its
// images at build time, or draw them at run time and cache them for long
// under a versioned URL.
//
// The package is pure Go: golang.org/x/image draws, and an opentype font
// draws the text. It needs no browser and no cgo.
package preview

import (
	"image"
	"image/color"
	"math"

	"golang.org/x/image/draw"
	"golang.org/x/image/font/opentype"
)

// Size is the pixel size of an image.
type Size struct{ W, H int }

// The standard sizes.
var (
	// OG is the link preview size of Open Graph, Discord and X.
	OG = Size{W: 1200, H: 630}
	// Square is the size of a tile on an index page.
	Square = Size{W: 600, H: 600}
)

// wide reports whether s is a wide image, with the text beside the images.
func (s Size) wide() bool { return s.W*10 > s.H*13 }

// Palette is the colors of an image. PaletteOf makes one from a theme.
type Palette struct {
	// Top and Bottom are the background, a vertical gradient.
	Top, Bottom color.RGBA
	// Glow is a soft light behind the images.
	Glow color.RGBA
	// Title, Text and Muted are the colors of the title, the subtitle and
	// the footer.
	Title, Text, Muted color.RGBA
}

// Fonts are the faces of an image. A nil font is the Inter font of this
// package: Bold for the title and Medium for the other text.
type Fonts struct {
	Title, Text *opentype.Font
	// TitleScale changes the size of the title, for a font that looks
	// smaller or larger than Inter at the same size. The default is 1.
	TitleScale float64
}

// Tile is a letter or a short word in a colored box, such as the letters of
// a word game. A row of tiles shows under the subtitle.
type Tile struct {
	Text string
	Fill color.RGBA
	Ink  color.RGBA
}

// Spec is what an image shows.
type Spec struct {
	// Title is the large text, such as the name of the site.
	Title string
	// Subtitle is one or two lines under the title. A square image leaves
	// it out.
	Subtitle string
	// Footer is the small line at the bottom, such as the host. A square
	// image leaves it out.
	Footer string
	// Logo is an optional image above the title of a wide image.
	Logo image.Image
	// Cards are the images that lie in a fan, such as card art. Use 1 to 7.
	// The middle one is on top.
	Cards []image.Image
	// Tiles are an optional row of tiles under the subtitle.
	Tiles []Tile
	// Art draws the picture in place of the fan of Cards.
	Art Art
	// Backdrop is an optional image that fills the background, darkened
	// into the palette.
	Backdrop image.Image
	Palette  Palette
	Fonts    Fonts
}

// Render draws s at size.
func Render(s Spec, size Size) (*image.RGBA, error) {
	f, err := s.Fonts.load()
	if err != nil {
		return nil, err
	}

	dst := image.NewRGBA(image.Rect(0, 0, size.W, size.H))
	background(dst, s)

	if size.wide() {
		err = renderWide(dst, s, f)
	} else {
		err = renderSquare(dst, s, f)
	}

	if err != nil {
		return nil, err
	}

	return dst, nil
}

// background fills dst with the gradient, the backdrop and the glow.
func background(dst *image.RGBA, s Spec) {
	b := dst.Bounds()
	p := s.Palette

	for y := range b.Dy() {
		t := float64(y) / float64(max(b.Dy()-1, 1))
		draw.Draw(dst, image.Rect(0, y, b.Dx(), y+1),
			image.NewUniform(mix(p.Top, p.Bottom, t)), image.Point{}, draw.Src)
	}

	if s.Backdrop != nil {
		backdrop(dst, s.Backdrop, p)
	}

	cx, cy := 0.72, 0.5
	if !(Size{W: b.Dx(), H: b.Dy()}).wide() {
		cx, cy = 0.5, 0.4
	}

	glow(dst, p.Glow, float64(b.Dx())*cx, float64(b.Dy())*cy, float64(b.Dy())*0.75)
}

// backdrop draws img to cover dst, then darkens it to the bottom color, so
// the text stays easy to read.
func backdrop(dst *image.RGBA, img image.Image, p Palette) {
	b := dst.Bounds()
	draw.CatmullRom.Scale(dst, cover(img.Bounds(), b), img, img.Bounds(), draw.Over, nil)

	shade := p.Bottom
	shade.A = 0xd0
	draw.Draw(dst, b, image.NewUniform(shade), image.Point{}, draw.Over)
}

// cover returns the rectangle that src fills to cover dst, centered.
func cover(src, dst image.Rectangle) image.Rectangle {
	s := math.Max(float64(dst.Dx())/float64(src.Dx()), float64(dst.Dy())/float64(src.Dy()))
	w, h := int(float64(src.Dx())*s), int(float64(src.Dy())*s)
	x, y := dst.Min.X+(dst.Dx()-w)/2, dst.Min.Y+(dst.Dy()-h)/2

	return image.Rect(x, y, x+w, y+h)
}

// glow adds a soft circle of light c at cx, cy with radius r.
func glow(dst *image.RGBA, c color.RGBA, cx, cy, r float64) {
	b := dst.Bounds()

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			d := math.Hypot(float64(x)-cx, float64(y)-cy) / r
			if d >= 1 {
				continue
			}

			t := (1 - d) * (1 - d) * float64(c.A) / 255
			o := dst.RGBAAt(x, y)
			dst.SetRGBA(x, y, mix(o, color.RGBA{c.R, c.G, c.B, 0xff}, t))
		}
	}
}

// mix returns a+(b-a)*t, opaque.
func mix(a, b color.RGBA, t float64) color.RGBA {
	m := func(x, y uint8) uint8 {
		return uint8(math.Round(float64(x) + (float64(y)-float64(x))*t))
	}

	return color.RGBA{m(a.R, b.R), m(a.G, b.G), m(a.B, b.B), 0xff}
}
