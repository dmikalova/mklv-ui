package preview

import (
	_ "embed"
	"image"
	"image/color"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

// The default fonts: Inter, under the SIL Open Font License (fonts/OFL.txt).
var (
	//go:embed fonts/Inter-Bold.ttf
	interBold []byte
	//go:embed fonts/Inter-Medium.ttf
	interMedium []byte
)

var defaults = sync.OnceValues(func() (Fonts, error) {
	bold, err := opentype.Parse(interBold)
	if err != nil {
		return Fonts{}, err
	}

	medium, err := opentype.Parse(interMedium)
	if err != nil {
		return Fonts{}, err
	}

	return Fonts{Title: bold, Text: medium}, nil
})

// DefaultFonts returns the Inter fonts of the package.
func DefaultFonts() (Fonts, error) { return defaults() }

// faces makes the faces of an image at the sizes that it needs.
type faces struct {
	titleFont, textFont *opentype.Font
	titleScale          float64
}

func (f Fonts) load() (faces, error) {
	d, err := defaults()
	if err != nil {
		return faces{}, err
	}

	out := faces{titleFont: f.Title, textFont: f.Text, titleScale: f.TitleScale}
	if out.titleFont == nil {
		out.titleFont = d.Title
	}

	if out.textFont == nil {
		out.textFont = d.Text
	}

	if out.titleScale <= 0 {
		out.titleScale = 1
	}

	return out, nil
}

func (f faces) title(size float64) (font.Face, error) { return newFace(f.titleFont, size) }

func (f faces) text(size float64) (font.Face, error) { return newFace(f.textFont, size) }

func newFace(f *opentype.Font, size float64) (font.Face, error) {
	return opentype.NewFace(
		f,
		&opentype.FaceOptions{Size: size, DPI: 72, Hinting: font.HintingNone},
	)
}

// textBox is lines of text in one face.
type textBox struct {
	face   font.Face
	lines  []string
	leader float64 // line height as a multiple of the size
}

func newTextBox(face font.Face, lines []string, leader float64) textBox {
	return textBox{face: face, lines: lines, leader: leader}
}

func (t textBox) lineHeight() float64 {
	m := t.face.Metrics()

	return float64(m.Ascent+m.Descent) / 64 * t.leader
}

func (t textBox) ascent() float64 { return float64(t.face.Metrics().Ascent) / 64 }

func (t textBox) height() float64 {
	if len(t.lines) == 0 {
		return 0
	}

	return t.lineHeight()*float64(len(t.lines)-1) + t.ascent() +
		float64(t.face.Metrics().Descent)/64*0.4
}

func (t textBox) width() int {
	w := 0
	for _, l := range t.lines {
		w = max(w, font.MeasureString(t.face, l).Ceil())
	}

	return w
}

// draw draws the lines with the top of the first line at y, and returns the
// y under the last line. A shadow above 0 draws a soft shadow under the
// letters, shadow pixels down.
func (t textBox) draw(dst *image.RGBA, x int, y float64, c color.RGBA, shadow float64) float64 {
	base := y + t.ascent()

	for i, l := range t.lines {
		by := int(base + float64(i)*t.lineHeight())
		if shadow > 0 {
			softShadow(dst, shadow, func(mask *image.Alpha) {
				drawText(mask, t.face, l, x, by+int(shadow*0.6), color.Alpha{A: 0xff})
			})
		}

		drawText(dst, t.face, l, x, by, c)
	}

	return y + t.height()
}

// fitText wraps s in the title face at size into at most lines lines of
// width pixels. If a word does not fit, it makes the size smaller.
func fitText(f faces, s string, size float64, width, lines int) (textBox, error) {
	for {
		face, err := f.title(size)
		if err != nil {
			return textBox{}, err
		}

		ls := wrap(face, s, width, 0)
		box := newTextBox(face, ls, 1.02)

		if (len(ls) <= lines && box.width() <= width) || size < 12 {
			return box, nil
		}

		size *= 0.94
	}
}

// wrap splits s into lines that fit in width pixels. With a limit above 0,
// the text stops after that many lines, and the last line ends with an
// ellipsis.
func wrap(face font.Face, s string, width, limit int) []string {
	var (
		out  []string
		line string
	)

	for w := range strings.FieldsSeq(s) {
		next := strings.TrimSpace(line + " " + w)
		if line != "" && font.MeasureString(face, next).Ceil() > width {
			out = append(out, line)
			next = w
		}

		line = next
	}

	if line != "" {
		out = append(out, line)
	}

	if limit > 0 && len(out) > limit {
		out = out[:limit]
		out[limit-1] = strings.TrimRight(out[limit-1], " .,;:") + "…"
	}

	return out
}

func drawText(dst drawImage, face font.Face, s string, x, y int, c color.Color) {
	d := font.Drawer{Dst: dst, Src: image.NewUniform(c), Face: face, Dot: fixed.P(x, y)}
	d.DrawString(s)
}
