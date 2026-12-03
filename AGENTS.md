# mklv-ui

Conventions for this repository. The vocabulary is in
[CONTEXT.md](CONTEXT.md).

## Validation

Run `mage ci:fix && mage ci:check` before you call work done. It must print
`ALL GREEN`.

## Package layout

| Path              | Role                                                         |
| ----------------- | ------------------------------------------------------------ |
| `theme`           | Specs to themes, contrast checks, the theme files and bundle |
| `cmd/mklv-theme`  | The CLI: `build`, `preview`, `sample` and `seeds`            |
| `static`          | Versioned static file URLs and the static file server        |
| `robots`          | The shared robots.txt policy and the `X-Robots-Tag` header   |
| `sitemap`         | `/sitemap.xml` from a URL list, with an index and parts      |
| `ratelimit`       | The request limits with the shared exempt paths, and buckets |
| `assets`          | The embedded browser scripts, such as `js/tz.js`             |
| `localday`        | The date of a reader from the `tz` cookie, up to UTC+14      |
| `feedback`        | The feedback form handler and the Discord webhook sender     |
| `icons`           | The SVG icons as templ components                            |

## Rules

- **Commit the generated templ code.** After a change to a `.templ` file, run
  `mage templ`. `ci:check` fails if a `_templ.go` file is not current. Add a
  new directory with `.templ` files to `templDirs` in `magefiles`.
- **An icon is decoration by default.** Keep `aria-hidden="true"`, the
  24-unit view box and the stroke in `currentColor` on every icon.
- **The sites keep their behavior.** A package here takes the place of copies
  in the sites. Do not remove a behavior that a site uses. Make a site
  difference an option.

- **A theme never ships below the contrast minimums.** `Build` fails rather
  than write a theme that fails a pair in `Pairs`. Do not lower `TextMin` or
  `UIMin`, and do not remove a pair to make a theme pass. Change the seed.
- **The roles are the public API.** Sites use the role names as CSS custom
  properties. Do not rename or remove a role without a change in every site.
- **Generated files pass the site's formatter.** The script output must stay
  in the layout that `deno fmt` and prettier give it.
- **Do not use `quantizer.QuantizeCelebi`.** In material v3.1.2 it can fold a
  large cluster into another one. `theme.quantize` uses the Wu quantizer and
  counts pixels by their nearest center.
