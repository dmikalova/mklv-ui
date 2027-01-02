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
| `lazylink`        | Links whose URL is not in the HTML, against endless crawls   |
| `gate`            | The script cookie gate of the costly pages, against crawlers |
| `httpx`           | The security headers and the trailing slash redirect         |
| `assets`          | The browser files: `ui.js`, `ui.css`, `tz.js`, Datastar      |
| `localday`        | The date of a reader from the `tz` cookie, up to UTC+14      |
| `lang`            | The language setting: the languages, the cookie, the pick    |
| `feedback`        | The feedback form handler; the inbox and Discord senders     |
| `icons`           | The SVG icons as templ components                            |
| `layout`          | The shell, header, search bar, menu, dialogs, 404, date nav  |
| `pwa`             | The app manifest, shortcuts and the cross-origin install     |
| `preview`         | The link preview and square tile images, drawn in pure Go    |
| `complete`        | The autocomplete combobox of a field, and a name list server |
| `peek`            | The card view: the hover peek, the dialog and the sections   |
| `facets`          | The filter sidebar: sections, values, counts, chips, orders  |
| `legal`           | The privacy policy and the terms of use, from a config       |

## Rules

- **Use a new browser feature as an enhancement.** A Baseline Newly available
  feature is allowed if the page still works without it. Do not add a
  polyfill. Do not use a feature that only one browser engine has.
- **Commit the generated templ code.** After a change to a `.templ` file, run
  `mage templ`. `ci:check` fails if a `_templ.go` file is not current. Add a
  new directory with `.templ` files to `templDirs` in `magefiles`.
- **An icon is decoration by default.** Keep `aria-hidden="true"`, the
  24-unit view box and the stroke in `currentColor` on every icon.
- **Draw an icon, never type it.** Use an `icons` component or a CSS mask,
  such as `.mk-remove`. A text character such as "×" sits off center.
- **The sites keep their behavior.** A package here takes the place of copies
  in the sites. Do not remove a behavior that a site uses. Make a site
  difference an option.

- **A theme never ships below the contrast minimums.** `Build` fails rather
  than write a theme that fails a pair in `Pairs`. Do not lower `TextMin` or
  `UIMin`, and do not remove a pair to make a theme pass. Change the seed.
- **The roles are the public API.** Sites use the role names as CSS custom
  properties. Do not rename or remove a role without a change in every site.
- **Generated files pass the format check.** Generated CSS, JS and SVG must
  already be in the layout that oxfmt gives them (project-standards ADR
  0013), so the format check of the gate passes on them.
- **Do not use `quantizer.QuantizeCelebi`.** In material v3.1.2 it can fold a
  large cluster into another one. `theme.quantize` uses the Wu quantizer and
  counts pixels by their nearest center.
- **The frame uses theme roles only.** `assets/css/ui.css` has no color
  value. Use a role, such as `var(--surface)`, or `color-mix` with a role.
  So the frame looks right in each theme, in dark and in light.
- **The frame is generic.** Do not put the text or the links of one family
  of sites here. keyforge-ui holds the KeyForge texts and settings.
- **No page has a footer.** The links to the legal pages, the credits and the
  source are in the About dialog. Do not add a footer or a row of links at the
  end of a page to a component.
- **The legal text is a promise.** A sentence in `legal` is on the page of each
  family of sites. Write there only what is true for each site on this stack.
  Put a fact of one family in its `legal.Config`. Do not add an option for one
  sentence: a site gives an item or a section.
- **The default look is the mklv look.** A config with no themes or no favicon
  gets `theme.DefaultThemes` and `theme/favicon.svg`. A family of sites sets
  its own look in its own library.
- **A select uses `mk-select`, and a site does not style it.** The class
  reserves the room of the arrow with a doubled-class rule. That holds only
  against class-level site rules: an ID rule or a later `background`
  shorthand still wins. When a site adds the class, it deletes its own select
  padding, background and arrow rules. A bare `select` keeps the
  low-specificity look. A file input and a corner close button
  (`mk-close mk-corner`) have their look here too. See "The controls" in the
  README.
- **A settings form uses one set of classes.** A card is `section.mk-section`
  (h2), a group is `fieldset.mk-group` with `legend.mk-group-title`, a switch
  is `label.mk-switch`, a radio or checkbox is `label.mk-choice`, and options
  under a switch are `fieldset.mk-nested` (the switch has
  `data-mk-depends="<id>"`, so `ui.js` disables it; CSS alone cannot lock
  inputs). A site does not set the size, weight, height or indent of
  these. See "Settings forms" in the README.
