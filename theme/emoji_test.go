package theme

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// emojiFaces writes the emoji CSS and returns the unicode-range of each rule,
// keyed by family.
func emojiFaces(t *testing.T, base string) (string, map[string][][]span) {
	t.Helper()
	var b bytes.Buffer
	if err := WriteEmojiCSS(&b, base); err != nil {
		t.Fatal(err)
	}
	css := b.String()
	faces := map[string][][]span{}
	rule := regexp.MustCompile(`(?s)font-family: "([^"]+)";.*?unicode-range: ([^;]+);`)
	for _, m := range rule.FindAllStringSubmatch(css, -1) {
		spans, err := parseUnicodeRange(m[2])
		if err != nil {
			t.Fatal(err)
		}
		faces[m[1]] = append(faces[m[1]], spans)
	}
	return css, faces
}

func covers(spans []span, r rune) bool {
	return slices.ContainsFunc(spans, func(s span) bool { return s.lo <= r && r <= s.hi })
}

func coveredBy(faces [][]span, r rune) bool {
	return slices.ContainsFunc(faces, func(s []span) bool { return covers(s, r) })
}

func TestWriteEmojiCSS(t *testing.T) {
	t.Parallel()
	css, faces := emojiFaces(t, "https://example.com/fonts/v50")
	if n := len(faces[EmojiFamily]); n != len(emojiChunks) {
		t.Errorf("%s has %d rules, want one per chunk (%d)", EmojiFamily, n, len(emojiChunks))
	}
	if n := len(faces[EmojiFirstFamily]); n == 0 || n > len(emojiChunks) {
		t.Errorf("%s has %d rules", EmojiFirstFamily, n)
	}
	for _, want := range []string{
		`url("https://example.com/fonts/v50/colrv1/0.woff2") format("woff2") tech(color-COLRv1),`,
		`url("https://example.com/fonts/v50/svg/0.woff2") format("woff2");`,
		"font-display: swap;",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("CSS does not contain %q", want)
		}
	}
	if n := strings.Count(css, "@font-face"); n != strings.Count(css, "tech(color-COLRv1)") {
		t.Errorf("not every rule gives the COLRv1 file with tech()")
	}
	// The first family takes the emoji presentation code points and the
	// joiners. It leaves the text-style ones to the text font.
	for _, r := range []rune{
		'🟨', '🟩', '🟦', '🟪', '😀', '🎉', '🇺', 0x1f3fd, 0x200d, 0xfe0f, 0x20e3, 0xe007f,
	} {
		if !coveredBy(faces[EmojiFirstFamily], r) {
			t.Errorf("%s does not cover U+%X", EmojiFirstFamily, r)
		}
		if !coveredBy(faces[EmojiFamily], r) {
			t.Errorf("%s does not cover U+%X", EmojiFamily, r)
		}
	}
	// No family takes Basic Latin or Latin-1, so the digits stay in the text
	// font and do not change width when the emoji font loads.
	for _, r := range []rune{' ', '#', '*', '0', '9', '©', '®'} {
		if coveredBy(faces[EmojiFirstFamily], r) || coveredBy(faces[EmojiFamily], r) {
			t.Errorf("an emoji family covers the Latin U+%X", r)
		}
	}
	for _, r := range []rune{'™', '↔', '▶', '❤', '☀', '✔'} {
		if coveredBy(faces[EmojiFirstFamily], r) {
			t.Errorf("%s covers the text-style U+%X", EmojiFirstFamily, r)
		}
		if !coveredBy(faces[EmojiFamily], r) {
			t.Errorf("%s does not cover U+%X", EmojiFamily, r)
		}
	}
}

func TestWriteEmojiCSSBase(t *testing.T) {
	t.Parallel()
	css, _ := emojiFaces(t, "/fonts/")
	if !strings.Contains(css, `url("/fonts/svg/1.woff2")`) {
		t.Error("a base with a slash got another slash")
	}
	for _, bad := range []string{"", `x"y`, "a b", "url(x)"} {
		if err := WriteEmojiCSS(&bytes.Buffer{}, bad); err == nil {
			t.Errorf("WriteEmojiCSS accepted the URL %q", bad)
		}
	}
}

func TestEmojiData(t *testing.T) {
	t.Parallel()
	for i, c := range emojiChunks {
		if _, err := parseUnicodeRange(c); err != nil {
			t.Errorf("chunk %d: %v", i, err)
		}
	}
	ep, err := parseHexSpans(emojiPresentation)
	if err != nil {
		t.Fatal(err)
	}
	if !covers(ep, '😀') || covers(ep, '❤') {
		t.Error("the emoji presentation table is wrong")
	}
}

func TestSpans(t *testing.T) {
	t.Parallel()
	got, err := parseUnicodeRange("U+30-39, U+23, U+3a, U+100-1ff, U+150")
	if err != nil {
		t.Fatal(err)
	}
	if s := formatUnicodeRange(got); s != "U+23, U+30-3a, U+100-1ff" {
		t.Errorf("merged = %s", s)
	}
	b, err := parseHexSpans("25-31 1f0-200")
	if err != nil {
		t.Fatal(err)
	}
	if s := formatUnicodeRange(intersectSpans(got, b)); s != "U+30-31, U+1f0-1ff" {
		t.Errorf("intersection = %s", s)
	}
	for _, bad := range []string{"30-39", "U+zz", "U+39-30", "U+110000"} {
		if _, err := parseUnicodeRange(bad); err == nil {
			t.Errorf("parseUnicodeRange accepted %q", bad)
		}
	}
	if _, err := parseHexSpans("1-zz"); err == nil {
		t.Error("parseHexSpans accepted a bad end")
	}
}
