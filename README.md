# mklv-ui

The shared UI framework for my sites. The sites use templ, Datastar and
Tailwind. The first part is themes.

## Themes

The `theme` package makes named color themes from seed colors:

1. A spec gives each theme a seed. It can also give an accent and a neutral.
2. [Material Color Utilities](https://github.com/material-foundation/material-color-utilities)
   (the Go port, [`github.com/Nadim147c/material`](https://github.com/Nadim147c/material))
   makes a dynamic color scheme from the seeds.
3. The package checks every text and border pair against the WCAG 2 minimums:
   4.5:1 for text and 3:1 for borders. If a pair fails, it raises the
   Material contrast level and tries again. If no level passes, the build
   fails.

The output is three files:

| File       | Use                                                                         |
| ---------- | --------------------------------------------------------------------------- |
| CSS        | One rule per theme. Each rule sets the color roles, such as `--surface`.    |
| Script     | Applies the saved theme before the first paint and binds the theme pickers. |
| Tailwind 4 | Maps each role to a Tailwind color, such as `bg-surface`.                   |

The default theme's rule also matches `:root`, so a page without the script
gets the default theme.

### Build a site's themes

Write a config file. The `out` paths are relative to it.

```json
{
  "mode": "dark",
  "default": "default",
  "variant": "fidelity",
  "cookie": { "name": "kf-theme", "domain": "keyforge.cards" },
  "themes": [
    {
      "name": "default",
      "label": "Default",
      "seed": "#f5a623",
      "neutral": "#2b1d33"
    },
    {
      "name": "untamed",
      "label": "Untamed",
      "seed": "#d46932",
      "accent": "#1f7f58"
    }
  ],
  "out": {
    "css": "public/theme.css",
    "script": "public/theme.js",
    "tailwind": "theme.tailwind.css",
    "preview": "tmp/preview.html"
  }
}
```

Run the command:

```bash
go run github.com/dmikalova/mklv-ui/cmd/mklv-theme@latest build themes.json
```

### Use the themes on a page

Load the script in the head. Do not defer it, so the theme applies before the
first paint.

```html
<script src="/theme.js"></script>
<link rel="stylesheet" href="/theme.css" />
```

Add a picker. The script fills it with the themes.

```html
<label>Theme <select data-theme-picker></select></label>
```

Other components can use `globalThis.mklvTheme`: `themes`, `get()` and
`set(name)`.

### Share the choice across sites

The script keeps the choice in a cookie on `cookie.domain`. Every site on that
domain and its subdomains reads the same cookie. On another host, such as
`localhost`, the cookie is for that host only.

### Use the self-hosted emoji font

The emoji font is optional. It shows emoji in the Noto Color Emoji style on
every system, not in the style of the system emoji font. To turn it on, add
`emoji.url` to the config. The URL is one version of the font files:

```json
{
  "emoji": {
    "url": "https://storage.googleapis.com/mklv-keyforge-cards-public/fonts/noto-color-emoji/v50/"
  }
}
```

The CSS then gets `@font-face` rules for two families. Each rule is one
chunk of the font with its `unicode-range`, so a browser downloads only the
chunks that a page uses. Each rule gives two files:

| Browser         | File                                                     |
| --------------- | -------------------------------------------------------- |
| Chrome, Firefox | `colrv1/<n>.woff2`, with `tech(color-COLRv1)`            |
| Safari          | `svg/<n>.woff2` (OpenType-SVG). Safari skips the COLRv1. |

Put both families in each font stack. Put `"Noto Color Emoji First"` first
and `"Noto Color Emoji"` after the text fonts, before the generic family:

```css
body {
  font-family:
    "Noto Color Emoji First", -apple-system, BlinkMacSystemFont, "Segoe UI",
    Roboto, "Noto Color Emoji", sans-serif;
}
```

- `"Noto Color Emoji First"` has only the code points that show as emoji with
  no variation selector, such as 🟨 and 😀. It does not take digits, `#`,
  `©`, `™` or arrows from the text font. It must be first: Safari gives
  `-apple-system` and `system-ui` the Apple emoji font, and never reaches a
  family after them.
- `"Noto Color Emoji"` has every code point of the font. In Chrome and
  Firefox it gives the Noto glyph to text-style symbols with an emoji
  variation selector, such as ❤️ and ☀️, where the text font has none.
- Safari shows the text-style symbols, such as ❤️ and ☀️, with the Apple
  emoji font.

The chunk table in `theme/emoji_data.go` is for version v50 of the font on
Google Fonts. Do not point `emoji.url` at another version without a new
table.

### Get seeds from an image

```bash
go run github.com/dmikalova/mklv-ui/cmd/mklv-theme@latest seeds icon.png
```

The command prints the image's color clusters and hue families. The `pick`
line gives a seed and an accent:

- The seed comes from the heaviest hue family. A family's weight is the sum of
  share × chroma over its clusters.
- The accent comes from the second family, if it weighs at least 20% of the
  first.

## Development

Run `mage ci:fix && mage ci:check`. It must print `ALL GREEN`.
