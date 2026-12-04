package theme

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"
)

// The emoji font families. WriteEmojiCSS defines both. A site puts
// EmojiFirstFamily first in a font stack and EmojiFamily after the text font:
//
//	font-family: "Noto Color Emoji First", -apple-system, sans-serif,
//	  "Noto Color Emoji";
//
// EmojiFirstFamily has only the code points that show as emoji with no
// variation selector, so it does not take digits, "#", "©" or arrows from the
// text font. It is first because Safari gives -apple-system and system-ui
// the Apple emoji font, and never reaches a family after them. EmojiFamily
// has every code point of the font. It gives text-style symbols such as "❤"
// the Noto glyph where the text font has none, in Chrome and Firefox.
const (
	EmojiFamily      = "Noto Color Emoji"
	EmojiFirstFamily = "Noto Color Emoji First"
)

// emojiJoiners are the code points that join or change an emoji sequence:
// the zero width joiner, the emoji variation selector, the keycap mark and
// the tag characters of the subdivision flags. The first family keeps them,
// so a sequence stays in one font.
// emojiLatin are the code points of Basic Latin and Latin-1 that the font has:
// the space, "#", "*", the digits, "©" and "®". No rule takes them. With them,
// the font takes the digits from the text font when a text font in the stack
// is not on the system, and the digits change width when the font loads.
var emojiLatin = span{0x20, 0xff}

var emojiJoiners = []span{
	{0x200d, 0x200d},
	{0x20e3, 0x20e3},
	{0xfe0f, 0xfe0f},
	{0xe0020, 0xe007f},
}

// span is an inclusive range of code points.
type span struct{ lo, hi rune }

// WriteEmojiCSS writes the @font-face rules of the self-hosted Noto Color
// Emoji font: one rule per chunk for EmojiFamily, and one rule per chunk for
// EmojiFirstFamily with only the emoji presentation code points. A browser
// gets only the chunks that a page uses.
//
// base is the URL of the font version, with the files at
// <base>colrv1/<i>.woff2 and <base>svg/<i>.woff2. Each rule gives the COLRv1
// file with tech(color-COLRv1), then the OpenType-SVG file. Chrome and
// Firefox take the COLRv1 file. Safari does not support COLRv1, skips it and
// takes the SVG file.
func WriteEmojiCSS(w io.Writer, base string) error {
	if base == "" || strings.ContainsAny(base, "\"'()\\ \n") {
		return fmt.Errorf("emoji url %q: give a URL with no quotes, spaces or parentheses", base)
	}
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	first, err := parseHexSpans(emojiPresentation)
	if err != nil {
		return err
	}
	first = mergeSpans(append(first, emojiJoiners...))
	var b strings.Builder
	for _, family := range []string{EmojiFamily, EmojiFirstFamily} {
		for i, chunk := range emojiChunks {
			spans, err := parseUnicodeRange(chunk)
			if err != nil {
				return fmt.Errorf("emoji chunk %d: %w", i, err)
			}
			if family == EmojiFirstFamily {
				spans = intersectSpans(spans, first)
			}
			spans = subtractSpan(spans, emojiLatin)
			if len(spans) == 0 {
				continue
			}
			fmt.Fprintf(&b, `
@font-face {
  font-family: %q;
  font-style: normal;
  font-weight: 400;
  font-display: swap;
  src:
    url("%scolrv1/%d.woff2") format("woff2") tech(color-COLRv1),
    url("%ssvg/%d.woff2") format("woff2");
  unicode-range: %s;
}
`, family, base, i, base, i, formatUnicodeRange(spans))
		}
	}
	_, err = io.WriteString(w, b.String())
	return err
}

// parseUnicodeRange parses a CSS unicode-range value such as
// "U+23, U+30-39".
func parseUnicodeRange(s string) ([]span, error) {
	var out []span
	for part := range strings.SplitSeq(s, ",") {
		hex, ok := strings.CutPrefix(strings.TrimSpace(part), "U+")
		if !ok {
			return nil, fmt.Errorf("unicode-range %q: %q has no U+", s, part)
		}
		sp, err := parseHexSpan(hex)
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return mergeSpans(out), nil
}

// parseHexSpans parses spans such as "23 30-39" separated by white space.
func parseHexSpans(s string) ([]span, error) {
	var out []span
	for f := range strings.FieldsSeq(s) {
		sp, err := parseHexSpan(f)
		if err != nil {
			return nil, err
		}
		out = append(out, sp)
	}
	return mergeSpans(out), nil
}

func parseHexSpan(s string) (span, error) {
	lo, hi, ok := strings.Cut(s, "-")
	if !ok {
		hi = lo
	}
	a, err := strconv.ParseUint(lo, 16, 32)
	if err != nil {
		return span{}, fmt.Errorf("code point %q: %w", s, err)
	}
	z, err := strconv.ParseUint(hi, 16, 32)
	if err != nil {
		return span{}, fmt.Errorf("code point %q: %w", s, err)
	}
	if z < a || z > 0x10ffff {
		return span{}, fmt.Errorf("code point range %q is not valid", s)
	}
	return span{rune(a), rune(z)}, nil
}

// mergeSpans sorts the spans and joins the ones that touch or overlap.
func mergeSpans(in []span) []span {
	s := slices.Clone(in)
	slices.SortFunc(s, func(a, b span) int { return int(a.lo - b.lo) })
	var out []span
	for _, sp := range s {
		if n := len(out); n > 0 && sp.lo <= out[n-1].hi+1 {
			out[n-1].hi = max(out[n-1].hi, sp.hi)
			continue
		}
		out = append(out, sp)
	}
	return out
}

// subtractSpan returns the code points of spans that are not in x. spans must
// be merged.
func subtractSpan(spans []span, x span) []span {
	var out []span
	for _, sp := range spans {
		if sp.hi < x.lo || sp.lo > x.hi {
			out = append(out, sp)
			continue
		}
		if sp.lo < x.lo {
			out = append(out, span{sp.lo, x.lo - 1})
		}
		if sp.hi > x.hi {
			out = append(out, span{x.hi + 1, sp.hi})
		}
	}
	return out
}

// intersectSpans returns the code points that are in both a and b. Both must
// be merged.
func intersectSpans(a, b []span) []span {
	var out []span
	i, j := 0, 0
	for i < len(a) && j < len(b) {
		lo, hi := max(a[i].lo, b[j].lo), min(a[i].hi, b[j].hi)
		if lo <= hi {
			out = append(out, span{lo, hi})
		}
		if a[i].hi < b[j].hi {
			i++
		} else {
			j++
		}
	}
	return out
}

func formatUnicodeRange(spans []span) string {
	parts := make([]string, len(spans))
	for i, sp := range spans {
		parts[i] = fmt.Sprintf("U+%x", sp.lo)
		if sp.hi != sp.lo {
			parts[i] += fmt.Sprintf("-%x", sp.hi)
		}
	}
	return strings.Join(parts, ", ")
}
