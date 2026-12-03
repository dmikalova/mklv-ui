# mklv-ui

Conventions for this repository. The vocabulary is in
[CONTEXT.md](CONTEXT.md).

## Validation

Run `mage ci:fix && mage ci:check` before you call work done. It must print
`ALL GREEN`.

## Package layout

| Path              | Role                                                         |
| ----------------- | ------------------------------------------------------------ |
| `theme`           | Specs to themes, the contrast checks, the CSS and the script |
| `cmd/mklv-theme`  | The CLI: `build`, `preview`, `sample` and `seeds`            |
| `static`          | Versioned static file URLs and the static file server        |
| `robots`          | The shared robots.txt policy and the `X-Robots-Tag` header   |
| `ratelimit`       | The request limits with the shared exempt paths, and buckets |
| `assets`          | The embedded browser scripts, such as `js/tz.js`             |
| `localday`        | The date of a reader from the `tz` cookie, up to UTC+14      |
| `feedback`        | The feedback form handler and the Discord webhook sender     |

## Rules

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
