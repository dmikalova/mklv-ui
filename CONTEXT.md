# Context

| Term      | Meaning                                                                                |
| --------- | -------------------------------------------------------------------------------------- |
| Seed      | The key color of a theme. The primary roles come from it.                              |
| Secondary | An optional color for the secondary roles.                                             |
| Tertiary  | An optional color for the tertiary roles. Accent is its old name.                      |
| Mode      | Dark or light. A site builds a default mode, and can build the other one.              |
| Method    | How `sample` picks one color in a region: `vivid` or `common`.                         |
| Neutral   | An optional color for the surface and outline roles.                                   |
| Role      | A named color that a page uses, such as `surface` or `on-primary`. A Material role.    |
| Theme     | The color of every role for one spec in one mode.                                      |
| Pair      | A foreground role on a background role, with the minimum WCAG contrast ratio.          |
| Variant   | The Material scheme variant. It decides how much of the seed chroma the roles keep.    |
| Cluster   | A group of near colors in an image, with its share of the opaque pixels.               |
| Family    | Clusters with near hues. Its weight is the sum of share times chroma.                  |
| Region    | A box in an image, as fractions of its width and height. `sample` reads a color there. |
| Source    | An optional image URL that the colors of a theme come from. The preview shows it.      |
| Picker    | A `<select data-theme-picker>` that the script fills and binds.                        |
| Base mode | The mode of the CSS rules without `data-mode`: the first mode that a site builds.      |
| System    | The mode choice that follows the reader's system setting. It is not a mode of a theme. |
| Bundle    | The theme CSS, script and favicons of a site, built in memory at start.                |
| Mark      | The favicon template as inline SVG, with `var(--role)` colors.                         |
| Look      | The themes and the mark of a site. The default is the mklv look.                       |
| Chunk     | One file of the emoji font, with the `unicode-range` of the code points in it.         |
| Asset     | A static file of a site. Its URL has the version of the file.                          |
| Version   | A short SHA-256 hash of a static file. The asset URL has it in `?v=`.                  |
| Mount     | A file tree that `static` serves under a name prefix, next to the files of the site.   |
| Policy    | The robots.txt text: `Public` for a public site, `App` for an app host.                |
| Robot tag | The `X-Robots-Tag` header. A query and the no-index paths get `noindex`.               |
| Sitemap   | The list of the pages of one host in `/sitemap.xml`, with an optional real `lastmod`.  |
| Part      | One file of a large sitemap, `/sitemaps/<n>.xml`. The index `/sitemap.xml` lists it.   |
| Provider  | A func that gives the sitemap URLs, at start or for each request.                      |
| Exempt    | A path prefix that the request limit skips, such as `/static/` or `/og/`.              |
| Bucket    | A token bucket for each client IP for one action, such as a feedback message.          |
| Gate      | The 403 page that sets the `mk_js` cookie and loads the URL again: `gate.Wrap`.        |
| Level     | Which clients get a request: `Open`, `Scripts` or `ScriptsOrEngine`.                   |
| Headers   | The security headers that `httpx.Headers` sets on each response. HSTS is HTTPS only.   |
| Trim      | The 301 redirect of `httpx.TrimSlash` from `/path/` to `/path`, with the query.        |
| tz cookie | The IANA time zone of the reader. `assets/js/tz.js` writes it. `localday` reads it.    |
| Local day | The date in the zone of the reader. It is never after the latest day.                  |
| Latest    | The date at UTC+14. A later date has not started anywhere, so a site hides it.         |
| Feedback  | A message from the feedback form of a site. A bingo suggestion is feedback too.        |
| Sender    | The place that `feedback` posts a message to: `Inbox` (the admin inbox) or `Discord`.  |
| Store     | An optional place where a site keeps each message, such as the bingo database.         |
| Honeypot  | A form field that people do not see. A post that fills it is from a bot.               |
| Problem   | The reason that a feedback post did not go through, such as `ProblemTooMany`.          |
| Icon      | A templ component that draws one 24-unit SVG in `currentColor`.                        |
| Shell     | The whole page of the layout package: the head, the header, the content, the dialogs.  |
| Header    | The bar at the top of each page: the mark, the logo, the name, the middle, the menu.   |
| Action    | An icon of a page in the header. Below 720px it moves into the menu.                   |
| Bar       | The search bar of a site in the middle of the header: `layout.SearchBar`.              |
| Skip link | The first Tab stop of a page. It jumps past the header to the content or the results.  |
| Dialog    | A native `<dialog>` of the menu: Theme, About, Help or Feedback.                       |
| Tile      | One theme in the theme dialog, in the colors of that theme.                            |
| Date nav  | The previous day, the calendar, the next day, Today and Random of a daily page.        |
| Preview   | An image of a site for a link preview (1200×630) or a tile on an index page (square).  |
| Card view | The picture, the title and the sections of one item, such as a card: `peek.Card`.      |
| Peek      | The card view next to a trigger on a hover or a keyboard focus. It takes no pointer.   |
| Trigger   | An element with `data-mk-peek`. It names its card view by a template ID or a URL.      |
| Section   | One part of a card view under the title, such as the text. A site picks its sections.  |
| Fan       | The images of a preview, such as card art, turned and laid over each other.            |
| Sidebar   | The filter panel of a search page, from the facets package. It holds sections.         |
| Diff view | The old and the new side of a change in two panes, with the changed words marked.      |
| Section   | One group of the sidebar, such as the houses: a heading and values, or a site body.    |
| Value     | One choice of a section: a link with the button role, its count and its bar.           |
| Strip     | The narrow sections on a phone: two columns that scroll sideways.                      |
| Order     | The order of the values of a section. The heading changes it. The browser keeps it.    |
| Legal     | The privacy policy or the terms of use of a family of sites: `legal.Pages`.            |
