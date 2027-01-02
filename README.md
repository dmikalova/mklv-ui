# mklv-ui

The shared UI framework for my sites. The sites use templ, Datastar and
Tailwind. It has the themes and the Go packages that the site servers share.

## Themes

The `theme` package makes named color themes from seed colors:

1. A spec gives each theme a seed. It can also give a secondary, a tertiary
   and a neutral color. `accent` is the old name of `tertiary`.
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

With the `fidelity` variant, the containers keep the input colors:
`--primary-container` is the seed, and `--secondary-container` and
`--tertiary-container` are the secondary and tertiary colors. The text on
each container is a tone of the same color, with at least 4.5:1 contrast.

### Light and dark modes

`mode` is the default mode: `dark`, `light` or `system`. `modes` lists every
mode to build. The first mode in `modes` is the base mode:

```json
{ "mode": "system", "modes": ["dark", "light"] }
```

- A theme in the base mode matches `[data-theme="name"]`.
- A theme in another mode matches `[data-theme="name"][data-mode="light"]`.
- The script sets `data-mode` from the `<cookie.name>-mode` cookie. With no
  cookie, the mode is the default mode.
- `data-mode` is always a mode that the site builds. The script changes
  `system` to the reader's system setting, and follows a change of it.
- With the `system` default, the CSS also has a
  `@media (prefers-color-scheme: light)` rule for `:root:not([data-mode])`.
  So a page that runs no script also follows the system setting.
- A `<select data-mode-picker>` gets the modes and `system`.

### Build the themes at start

A Go site does not commit generated theme files. It defines a
`theme.Config` in Go and builds a `theme.Bundle` at start:

```go
bundle, err := theme.NewBundle(theme.Config{
    Default: "default",
    Mode:    theme.System,
    Variant: theme.Fidelity,
    Cookie:  theme.Cookie{Name: "kf-theme", Domain: "keyforge.cards"},
    Themes:  specs,
    Favicon: faviconTemplate,
})
// ...
files := static.New(siteFS, static.Mount(assets.Prefix, assets.FS), bundle.Mount())
```

- Only `Cookie` is required. The mklv look takes the place of each part that
  the config leaves empty:

  | Field     | Default                                                     |
  | --------- | ----------------------------------------------------------- |
  | `Themes`  | `theme.DefaultThemes()`, such as `moss` and `slate`         |
  | `Default` | `moss`. A config with its own `Themes` must give it         |
  | `Mode`    | `system`                                                    |
  | `Favicon` | The mklv mark in `theme/favicon.svg`: the letters MK and LV |

- The bundle has `theme.css`, `theme.js` and `favicon/<theme>-<mode>.svg`
  under `mklv-theme/`. `files.Asset(theme.CSSFile)` and
  `files.Asset(theme.ScriptFile)` give their versioned URLs.
- The script links each favicon with its version, so each URL can have the
  cache lifetime of one year.
- `bundle.DefaultFavicon()` is the favicon of the default theme in the base
  mode, for the `<link rel="icon">` of the page.
- `bundle.Mark()` is the favicon template as inline SVG. Each role is
  `var(--role)`, so the mark follows the theme at once.
- `NewBundle` fails if a theme fails a contrast check. Call it in a unit test
  of the site, so a bad theme fails CI, not the start of the server.

### Build a site's themes with the command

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
      "secondary": "#1f7f58"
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

Other components can use `globalThis.mklvTheme`: `themes`, `modes`, `get()`,
`set(name)`, `getMode()`, `setMode(mode)` and `favicon(name, mode)`. After
each change, the script sends the event `mklv:theme` on the document, with
`{theme, mode}` in `detail`.

### Share the choice across sites

The script keeps the choice in a cookie on `cookie.domain`. Every site on that
domain and its subdomains reads the same cookie. On another host, such as
`localhost`, the cookie is for that host only.

### Give each theme a favicon

Write an SVG template. Name its colors as role placeholders, such as
`{{primary-container}}`. Use roles that the contrast checks test together,
such as `{{on-primary-container}}` on `{{primary-container}}`:

```svg
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32">
  <rect width="32" height="32" rx="7" fill="{{primary-container}}" />
  <path d="..." stroke="{{on-primary-container}}" />
</svg>
```

Add `favicon` to the config:

```json
{
  "favicon": {
    "template": "favicon.svg",
    "dir": "../static/img/favicon",
    "url": "/static/img/favicon/",
    "default": "../static/img/favicon.svg"
  }
}
```

- `build` writes `<dir>/<theme>-<mode>.svg` for each theme and mode.
- `default` is optional. It gets the default theme's favicon in the default
  mode, for pages that run no script.
- The script points the page's `<link rel="icon">` at
  `<url><theme>-<mode>.svg`, and changes it when the reader changes the
  theme or the mode.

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
chunks that a page uses. In a Go site the rules are in the bundle file
`emoji.css`, and `layout.Shell` adds it after the load event. So the emoji
font never takes bandwidth from the first paint. Until it loads, emoji show
in the system emoji font. The `mklv-theme build` command still puts the
rules in `theme.css`. Each rule gives two files:

| Browser         | File                                                     |
| --------------- | -------------------------------------------------------- |
| Chrome, Firefox | `colrv1/<n>.woff2`, with `tech(color-COLRv1)`            |
| Safari          | `svg/<n>.woff2` (OpenType-SVG). Safari skips the COLRv1. |

Put both families in each font stack. Put `"Noto Color Emoji First"` first
and `"Noto Color Emoji"` last, after the generic family:

```css
body {
  font-family:
    "Noto Color Emoji First", -apple-system, BlinkMacSystemFont, "Segoe UI",
    Roboto, sans-serif, "Noto Color Emoji";
}
```

- No rule of either family has a code point of Basic Latin or Latin-1
  (U+0020 to U+00FF). So the emoji font never takes the space, the digits,
  `#`, `©` or `®` from the text font. Before, on a system without the text
  fonts of the stack, such as Linux, the digits came from the emoji font.
  They changed width when the font loaded, and the lines moved. A keycap
  emoji, such as #️⃣, keeps its base character in the text font.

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

### See all the themes on one page

```bash
go run github.com/dmikalova/mklv-ui/cmd/mklv-theme@latest preview themes.json tmp/preview.html
```

The page shows each theme next to the others: sample text and controls on
the theme's surfaces, every color role, the input colors, and the lowest
contrast ratios. If a theme has a `source` image URL, the page shows the
image too. The `build` command also writes this page if the config sets
`out.preview`.

### Sample colors from regions of images

Use `sample` if the colors are at a known place in a set of images, such as
the title banner of a card frame. Write a sample file:

```json
{
  "themes": "themes.json",
  "regions": {
    "seed": { "box": [0.12, 0.545, 0.88, 0.58], "method": "vivid" },
    "secondary": { "box": [0.37, 0.615, 0.43, 0.63], "method": "common" },
    "tertiary": { "box": [0.1, 0.66, 0.9, 0.9], "method": "common" }
  },
  "images": {
    "untamed": [
      "https://example.com/cards/388.webp",
      "https://example.com/cards/354.webp"
    ]
  }
}
```

- `themes` is the config file to update. The path is relative to the sample
  file.
- `regions` maps a theme color (`seed`, `secondary`, `tertiary` or
  `neutral`) to a region:
  - `box` is `[x0, y0, x1, y1]`, as fractions of the image's width and
    height.
  - `method` is how the command picks one color in the box.
- `images` maps a theme name to its images: URLs, or paths relative to the
  sample file.

Run the command:

```bash
go run github.com/dmikalova/mklv-ui/cmd/mklv-theme@latest sample samples.json
```

For each theme and region, the command reads the box in each image and
splits its pixels into clusters. The method picks one cluster, and the color
is the average of the cluster's pixels, not one pixel:

| Method   | Cluster                                     | Use it for                                    |
| -------- | ------------------------------------------- | --------------------------------------------- |
| `vivid`  | The heaviest hue family: large and colorful | A colorful area with text or shading on it    |
| `common` | The most pixels, gray or not                | A patch of one color, also a gray or pale one |

If a `vivid` box has no hue family, the command picks like `common`. Of the
colors, one per image, the command keeps the medoid: the color nearest to
the others. So one image with another look does not change the result, if
most images agree. Give each theme three images or more.

The command writes the colors into the config file, and sets the theme's
`source` to its first image URL. Then run `build`.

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

## Static files

The `static` package serves the static files of a site with versioned URLs.
Embed the static directory and make one `Files` value:

```go
//go:embed static
var embedded embed.FS

var Files = static.New(must(fs.Sub(embedded, "static")))
```

- `Files.Asset("css/app.css")` gives `/static/css/app.css?v=<version>`. The
  version is a short SHA-256 hash of the file. A deploy that changes a file
  changes its URL.
- `Files.HasAsset(name)` tells if the file exists.
- `Files.Handler()` serves the files. Route the base path to it:
  `mux.Handle("GET /static/", Files.Handler())`.
- `Files.File(name)` serves one file at a fixed URL, such as `/favicon.svg`
  or `/manifest.webmanifest`.

The cache lifetime depends on the URL:

| URL                                | `Cache-Control`                       |
| ---------------------------------- | ------------------------------------- |
| The current version of the file    | `public, max-age=31536000, immutable` |
| No version, an old version, `File` | `public, max-age=3600`                |
| A name that is not a file          | 404                                   |

`static.Mount(prefix, fsys)` adds another file tree under a name prefix,
such as `mklv-ui/`. All the trees use the same base path. `static.Base(path)`
changes the base path from `/static/`.

## Crawler policy

The `robots` package keeps the crawler policy of the sites. Change the policy
here, and every site gets the change with the next release.

```go
mux.Handle("GET /robots.txt", robots.Handler())
```

- `robots.Public` is the default policy. Search engines can index the pages.
  AI crawlers cannot. Search engines skip a URL with a query, `/api/`,
  `/batch` and `/results`.
- `robots.Policy(robots.App)` is for a host that serves an app and no public
  pages. No crawler gets access.
- `robots.Extra(lines...)` adds lines to the end of the policy, such as
  `Allow: /og.jpg`. The last group of the public policy is `User-agent: *`.
- `robots.Sitemap(url)` adds a `Sitemap:` line after the groups. Give the
  absolute URL of the sitemap of the same host. A robots.txt is for one host,
  so a server with two hosts serves a different robots.txt on each host.

`robots.Middleware(h, robots.DefaultNoIndex...)` sets the `X-Robots-Tag`
header. A URL with a query, or with a path that starts with one of the
prefixes, gets `noindex, nofollow, noai, noimageai`. Other URLs get
`noai, noimageai`.

## Sitemap

The `sitemap` package serves `/sitemap.xml` in the
[sitemaps.org](https://www.sitemaps.org/protocol.html) format. A provider
gives the list of URLs:

```go
h := sitemap.Handler(sitemap.Static(
    sitemap.URL{Loc: "https://learn.keyforge.cards/"},
    sitemap.URL{Loc: "https://learn.keyforge.cards/glossary", LastMod: built},
))
mux.Handle("GET "+sitemap.Path, h)
mux.Handle("GET "+sitemap.PartPattern, h)
mux.Handle("GET /robots.txt", robots.Handler(
    robots.Sitemap("https://learn.keyforge.cards"+sitemap.Path),
))
```

- `sitemap.Static(urls...)` is a fixed list, such as a list that the site
  builds at start.
- A `sitemap.Provider` func builds the list from the data of the site. The
  handler calls it for each request. If it returns an error, the response is
  500.
- Each `Loc` must be an absolute `http` or `https` URL on the host of the
  site. The handler escapes it for XML.
- `LastMod` is optional. Give a real date, such as the date of the content or
  of the deploy. A zero `LastMod` writes no `<lastmod>`. Do not invent one.
- The response has `Content-Type: application/xml; charset=utf-8` and
  `Cache-Control: public, max-age=86400`.

One sitemap file holds at most 50,000 URLs and 50 MB. If the list is larger,
`/sitemap.xml` is a sitemap index, and the parts are `/sitemaps/1.xml`,
`/sitemaps/2.xml` and so on. The part URLs use the scheme and host of the
first URL. Route `sitemap.PartPattern` too, so the parts work when the list
grows. `sitemap.PartSize(n)` sets a smaller part size.

## Security headers and trailing slashes

The `httpx` package holds the HTTP middleware that every site shares. Wrap
the routes once. Put `Headers` outside `TrimSlash`, so a redirect gets the
headers too:

```go
h := httpx.Headers(httpx.TrimSlash(mux))
return ratelimit.Wrap(compress.Wrap(h, compress.Default))
```

`httpx.Headers(h, opts...)` sets these headers on each response:

| Header                      | Value                                 |
| --------------------------- | ------------------------------------- |
| `X-Content-Type-Options`    | `nosniff`                             |
| `Referrer-Policy`           | `strict-origin-when-cross-origin`     |
| `X-Frame-Options`           | `DENY`                                |
| `Strict-Transport-Security` | `max-age=63072000; includeSubDomains` |

- The `Strict-Transport-Security` header is only on an HTTPS request:
  `r.TLS` is set, or `X-Forwarded-Proto` is `https`. Cloud Run sets
  `X-Forwarded-Proto`. `httpx.HTTPS(r)` gives the same test.
- The options keep the differences of a site:

| Option                   | Use                                                        |
| ------------------------ | ---------------------------------------------------------- |
| `WithReferrer(v)`        | Another `Referrer-Policy`, such as `no-referrer`           |
| `WithFrame(v)`           | Another `X-Frame-Options`, such as `SAMEORIGIN`            |
| `WithHSTS(v)`            | Another `Strict-Transport-Security`                        |
| `With(name, value)`      | One more header, such as a `Content-Security-Policy`       |
| `WithFunc(name, f)`      | One more header from the request, such as `X-Robots-Tag`   |

An empty value turns a header off. `WithFunc` sets no header if `f`
returns an empty value. For the robot tag of a public site:

```go
httpx.WithFunc("X-Robots-Tag", func(r *http.Request) string {
    return robots.Tag(r, noIndex...)
})
```

`httpx.TrimSlash(h, keep...)` sends a GET or HEAD request for `/path/` to
`/path` with 301:

- It keeps the query: `/syntax/?q=x` goes to `/syntax?q=x`.
- `/` does not change. Other methods, such as POST, do not change.
- A path under one of the `keep` prefixes does not change. Give the prefix
  of a route that serves directories.
- A path that is not clean, such as `//host/`, `/%5Chost/` or `/a/../b/`,
  does not change. So the redirect never goes to another host.

## Script cookie gate

The `gate` package keeps the costly pages of a site for the clients that run
scripts. A crawler with thousands of IPs passes every limit for each IP, but
it runs no scripts. The gate answers it with 403 and a page of less than
1 KB. The page sets the `mk_js` cookie and loads the URL again, so a browser
passes in one more request. The cookie is not a secret and it identifies
nobody.

Put the gate before the other middleware, so a stopped request costs almost
nothing:

```go
return gate.Wrap(ratelimit.Wrap(compress.Wrap(h, compress.Default)), gate.Config{
    Title:  "KF Cards Gallery",
    Task:   "see the cards",
    Domain: "keyforge.cards",
    Pass:   []string{client.CookieName},
    Level: func(r *http.Request) gate.Level {
        if r.URL.Path == "/" && r.URL.Query().Get("q") != "" {
            return gate.Scripts
        }

        return gate.Open
    },
})
```

- `Level` gives the level of each GET or HEAD request. The site decides
  which pages are costly. Other methods pass.
  - `gate.Open`: every client passes.
  - `gate.Scripts`: a client with the cookie and a link preview bot pass.
  - `gate.ScriptsOrEngine`: a search engine passes too. Use it for a page
    that must stay in a search index.
- `Pass` holds the names of other cookies that pass, such as the session
  cookie of a sign-in.
- `Domain` is the parent domain of the cookie. Every site of the domain then
  shares one cookie. On another host, such as localhost, the cookie is for
  that host only.
- `Title` and `Task` are the texts of the gate page: "Turn on JavaScript to
  see the cards."
- `gate.PreviewAgents` and `gate.SearchAgents` are the bot lists. The gate
  does not check the address of a client, so a crawler that takes the name of
  a bot passes.
- Do not put a route that a server or a bot reads behind the gate, such as an
  API or an image.

Set `Gate` and `GateDomain` of the `layout.Site`. Each page then loads
`assets.Gate`, which sets the cookie. A reader who starts on an open page
does not meet the gate page. List the cookie in the privacy section of the
site (project-standards ADR 0012).

A test sends `gate.Cookie` to pass the gate:

```go
r.AddCookie(&http.Cookie{Name: gate.Cookie, Value: "1"})
```

`gate.Redirect(config)` serves the same page as a 200 that an edge can keep.
Route it on `gate.RedirectPath` (`/_gate`) when an edge, such as Cloudflare,
stops the requests before the site. The edge sends a request there with its
own URL after a `#`, and the page goes back to that path.

## Request limits

The `ratelimit` package puts the routes of a site behind the per-IP request
limits of project-standards `web/ratelimit`:

```go
return ratelimit.Wrap(compress.Wrap(httpx.Headers(httpx.TrimSlash(mux)), compress.Default))
```

The limit skips the project-standards paths (`/static/`, `/health` and
`/robots.txt`) and the paths in `SiteExempt`: `/favicon`, `/og.jpg` and
`/og/`. Chat apps fetch the link preview images from a few shared IPs. Give
the other paths of a site as arguments: `ratelimit.Wrap(h, "/manifest.webmanifest")`.
Set `RATE_LIMIT_DISABLED=true` to turn the limit off.

`ratelimit.NewBucket(every, burst)` gives a token bucket for each client IP
for one action, such as a new random board or a feedback message.
`Bucket.Allow(ip, n, now)` takes `n` tokens. `ratelimit.ClientIP(r)` gives the
last `X-Forwarded-For` entry, which a client cannot forge.

## Browser files

The `assets` package holds the scripts that the Go packages need on the page.
Mount it next to the static files of the site:

```go
var Files = static.New(siteFS, static.Mount(assets.Prefix, assets.FS))
```

Then `Files.Asset(assets.TZ)` is the URL of the tz cookie script, under
`/static/mklv-ui/`.

| Name              | File                  | Use                                             |
| ----------------- | --------------------- | ----------------------------------------------- |
| `assets.UI`       | `js/ui.js`            | The menu, the dialogs and the keys of `layout`  |
| `assets.UICSS`    | `css/ui.css`          | The style of `layout`, in theme roles only      |
| `assets.Calendar` | `js/calendar.js`      | The month buttons and the day status            |
| `assets.Feedback` | `js/feedback.js`      | The feedback form                               |
| `assets.TZ`       | `js/tz.js`            | The tz cookie                                   |
| `assets.Gate`     | `js/gate.js`          | The gate cookie                                 |
| `assets.Account`  | `js/account.js`       | The account slot of a shared sign-in service    |
| `assets.Views`    | `js/views.js`         | The page view count of `Account.Views`          |
| `assets.Datastar` | `js/datastar.min.js`  | Datastar v1.0.5, the one copy that sites share  |

The Datastar file is minified upstream code. Its name ends in `.min.js`, so
the formatter skips it. The license is in [NOTICE](NOTICE).

## Local day

The `localday` package finds the date of a reader from the `tz` cookie. The
day changes at the local midnight of the reader.

Load the cookie script before the site script. Set `data-domain` to share
one cookie with every site of the domain:

```html
<script src="/static/mklv-ui/js/tz.js?v=..." data-domain="keyforge.cards"></script>
```

With the page frame, set `layout.Site.TZ` and `TZDomain`. Then `Shell`
loads the script before the scripts of the site.

- The script writes `tz=<IANA zone>; Path=/; Max-Age=31536000; SameSite=Lax`
  when the zone changed. It adds `Domain=<data-domain>` on that domain and
  its subdomains, and `Secure` on https.
- `globalThis.mklvTZ` holds `zone`, `before` and `changed`, and the helpers
  `read()`, `sync()`, `localDay(date)` and `reloadOnce(key)`.
- A site can load today's page again when the script wrote a new zone and
  the served day is not the local day. Use `reloadOnce(key)`. It loads the
  page again one time each day.

On the server:

| Function                     | Result                                                     |
| ---------------------------- | ---------------------------------------------------------- |
| `Zone(r)`                    | The zone of the cookie. UTC if the name is bad or missing. |
| `Today(now, loc)`            | The date in `loc`, as 00:00 UTC on that date.              |
| `ForRequest(w, r, now)`      | `Today` for the reader of `r`. It adds `Vary: Cookie`.     |
| `Latest(now)`                | The date at UTC+14: the latest date that has started.      |
| `Playable(day, first, now)`  | True if `day` is from `first` to `Latest(now)`.            |
| `Vary(w)`                    | Adds `Cookie` to the `Vary` header.                        |

A page that depends on the cookie must vary by it, so a cache does not give
the page of one zone to another zone.

## Feedback

The `feedback` package takes the messages of the feedback form of a site
and sends them to the admin inbox of the login service. The maintainer
reads them at `https://admin.keyforge.cards/inbox` (login ADR 0003).

```go
webhook, err := feedback.ReadWebhook(feedback.DefaultSecretsPath)
// ...
fb := feedback.New(feedback.Config{
    Site:     "keyfordle.keyforge.cards",
    Sender:   feedback.NewSender(webhook),
    Describe: feedback.Day("Day", "date", nil),
})
if fb.Enabled() {
    mux.Handle("POST /api/feedback", fb)
}
```

The form posts a JSON object: `message`, `page` and other string fields,
such as `date`. The handler does these steps in order:

1. It refuses the post with 503 if the handler is not enabled.
2. It answers a post with the honeypot field (`website`) as if it worked.
   People do not see that field, so only bots fill it.
3. It checks the length of the message: 1 to 1500 characters.
4. It checks the limit of the client IP: five messages, then one each two
   minutes.
5. If `Config.Store` is set, it stores the message. Then a failed send is
   logged, and the reader gets a success.
6. It sends the message to the Sender. The title is `<Site> feedback`, with
   `#<ID>` for a stored message. The fields are `Page` and the fields of
   `Config.Describe`.

The default answer is 204, or a JSON error `{"error": "..."}`. Set
`Config.Respond` to write another answer, such as a Datastar patch. The
`Result` has the `Problem` and a default text.

| Config                            | Use                                                         |
| --------------------------------- | ----------------------------------------------------------- |
| `Store`                           | Keep each message, such as in the bingo database.           |
| `Describe`                        | Add the fields of the site. `feedback.Day` adds the day.    |
| `Respond`                         | Write the answer. The default is `RespondJSON`.             |
| `MessageField`, `HoneypotField`   | The JSON fields. The defaults are `message` and `website`.  |
| `MaxMessage`, `Every`, `Burst`    | The limits. The defaults are 1500, 2 minutes and 5.         |
| `Title`, `Origins`                | The title and the page URL prefixes. They come from `Site`. |

`feedback.NewSender(webhook)` gives the Sender of a site:

- On Cloud Run (`K_SERVICE` is set): `feedback.Inbox`, with the Discord
  webhook as the fallback.
- Elsewhere, such as local work and tests: the Discord webhook only. An empty
  webhook turns it off.

`FEEDBACK_INBOX_URL` replaces the inbox URL, also outside Cloud Run. The value
`off` turns the inbox off.

`feedback.Inbox` posts JSON to `https://admin.keyforge.cards/hooks/feedback`.
The post has a Google ID token of the service account of the site, from the
Cloud Run metadata server. The login service takes only the service accounts
of its list, so the site needs no shared secret. A new site must go on that
list (`INBOX_SENDERS` in the login stack of the infrastructure repository).
The post has the page and the follow-up in their own values. If the post
fails, the reader sees an error, and `feedback.Alert` sends a short notice of
the failure to Discord. The notice does not have the text of the message.

`feedback.Discord` posts to a webhook. It tries again after a timeout, a 429
or a 5xx, up to three tries in all. Discord does not act on a mention in a
message. The webhook URL never appears in an error.

### The form script

`assets.Feedback` posts a form with `id="feedback-form"`. The form needs a
`#feedback-text` text area, a `#feedback-status` element and a submit button.
The script sends the message, the page URL and each `data-*` attribute of the
form, such as `data-date`. `data-endpoint` changes the URL from
`/api/feedback`. After a success, the script closes the dialog of the form
and sends the event `mklv:feedback-sent` on the form.

## Icons

The `icons` package holds the SVG icons of the sites as templ components.
Each icon has a 24-unit view box and round strokes in `currentColor`, so it
takes the text color. An icon has `aria-hidden="true"`. Put the label on the
button or the link:

```templ
<button type="button" aria-label="Close">
    @icons.Close(icons.Size(16))
</button>
```

| Icon                          | Use                                         |
| ----------------------------- | ------------------------------------------- |
| `Close`                       | The close button of a dialog                |
| `Calendar`, `Today`           | A day or week picker, a link to today       |
| `Random`, `Shuffle`           | A random card, puzzle, board or day         |
| `Palette`                     | The theme picker                            |
| `Feedback`                    | The feedback button                         |
| `Chart`                       | The statistics                              |
| `Copy`, `Share`, `Print`      | Copy, share and print buttons               |
| `Download`                    | A download link                             |
| `Menu`                        | The menu button on a narrow screen          |
| `Search`                      | A search field                              |
| `Info`, `Help`                | An about page, the rules or the help        |
| `ChevronLeft`, `ChevronRight` | The previous and the next day, week, month  |

The options change one icon:

- `icons.Class("icon")` sets the class.
- `icons.Size(18)` sets the width and the height. Without it, CSS sets the
  size.
- `icons.Stroke(2)` sets the stroke width. Each icon has its own default.
- `icons.Label("Search")` gives the icon `role="img"` and an `aria-label`,
  for an icon with no label around it.

`icons.All` maps the name of each icon to its function.

## Page frame

The `layout` package holds the frame that every page of a site shares. A
site makes one `layout.Site` at start, and renders each page in
`layout.Shell`:

```templ
templ SearchPage(v View) {
    @layout.Shell(site, layout.Page{Title: "Search", Middle: searchBar(v), Wide: true}) {
        <main>...</main>
    }
}
```

`Site.Files` must have the assets and the theme bundle mounted:

```go
files := static.New(siteFS, static.Mount(assets.Prefix, assets.FS), bundle.Mount())
```

### The shell

`Shell` writes the whole page. The head gets these parts from `Site` and
`Page`:

- The title, the description, `noindex`, the canonical link, and the Open
  Graph and Twitter tags.
- `theme-color` for dark and light, the favicon with its version, the web
  app manifest and the home screen icon.
- The font preloads, the theme script (not deferred), the theme CSS,
  `ui.css`, and the style sheets and scripts of the site.
- The shared Datastar module, if `Site.Datastar` is set.

### The header

The header stays at the top of the screen on every page. From left to
right:

1. The mark: the favicon template as inline SVG. It links to `Site.Parent`.
2. The logo and the page name. They link to the home page of the site.
3. `Page.Middle`: a search bar (with `Page.Wide`), the date navigation or
   section links. Without it, the middle is empty.
4. `Page.Actions`: the icons of the page, such as Random.
5. `Page.Account`: a slot for a sign-in item. It is optional. Without it,
   `Site.Account` fills the slot from a shared sign-in service. With
   `Account.Views`, each page also posts its path to the page view counter
   of the service (`js/views.js`). The counter uses no cookie of its own.
   The header shows the last known account state from localStorage before
   the first paint. With `Account.Hint`, it shows the state only while the
   hint cookie of the service is there. So a sign-out on one site of the
   domain also clears the avatar on the other sites. Without the hint
   cookie, the page also does not ask the service, so a signed-out page
   sends it no request. A 401 answer expires a stale hint cookie.
6. The menu button. Its menu has the page actions on a narrow screen, then
   Feedback, About, Theme and the help.

| Width                    | Header                                                     |
| ------------------------ | ---------------------------------------------------------- |
| Above 720px              | One line. The actions are icons.                           |
| 720px or below           | The middle is on line two. The actions are in the menu.    |
| 720px or below, scrolled | One line: the middle and the menu button.                  |

`layout.ActionIcon` and `layout.ActionItem` give the markup of one action.
A site uses them to patch an action, such as a link that changes with the
search.

### The search bar

`layout.SearchBar(layout.Bar{...})` is the search bar of a site, for
`Page.Middle` with `Page.Wide`. Every site has the same bar: a rounded box,
the query in a monospace font, the error line under it, and the Search
button. Below 720px the Search button is hidden, because Enter sends the
query.

- `Bar.Example` makes the hint `Try <example>`. Give another short query
  on each page load, so the hint teaches the query language.
- `Bar.Form` and `Bar.Input` add the wiring of the site, such as the
  Datastar attributes and the combobox attributes of a completion list.
- `Bar.Drop` floats under the field, after the error line. `Bar.List` comes
  after the field, such as the list of a `complete.Box`.
- The ids are fixed: `bar`, `q` and `qerror`. A live search sends
  `layout.QueryError(msg)` to change the error line.

### Focus and the skip link

`ui.css` gives every element with `:focus-visible` the same mark: a 2px
outline in the `--primary` role. A hover can show a border, but a focus
always shows the outline.

The first stop of the Tab key is a skip link. It is off the screen until it
has the focus. It jumps past the header to the content, or to the results
with `Page.Results` (the id of the results), as "Skip to results".

### The dialogs

The dialogs are native `<dialog>` elements. `ui.js` opens them.

| Dialog   | Content                                                                        |
| -------- | ------------------------------------------------------------------------------ |
| Theme    | A tile for each theme, in the colors of that theme. Dark, Light and System.    |
| About    | `About.Intro`, the credits, the privacy section, the disclaimer, the source.   |
| Help     | `Help.Content`, or the HTML at `Help.Src`, and the keys.                       |
| Feedback | The feedback form of `assets.Feedback`. Only with `Site.Feedback`.             |

A click on a theme tile applies the theme at once. The dialog stays open.

### The form parts

| Class          | Use                                                                        |
| -------------- | -------------------------------------------------------------------------- |
| `mk-list`      | A list of rows with a line between them, such as the items of a dialog.    |
| `mk-list-main` | The text of a row: a name, and an `mk-list-note` under it.                 |
| `mk-form-row`  | A text field, a select and a button on one line. It wraps when narrow.     |
| `mk-small`     | With `mk-icon-btn`, a smaller round button for the actions of a row.       |
| `mk-stepper`   | A number field between a minus and a plus button. It grows with its value. |
| `mk-float`     | A field and its `label` after it: the label sits on the top border.        |

### The controls

A select, a file button and a corner close button. Sites use these classes
and do not write their own.

```html
<!-- A select: the class, and no padding rule of the site. -->
<select class="mk-select" name="camera">...</select>
<select class="mk-select mk-block">...</select> <!-- full width -->

<!-- A file input: the button looks like an mk-button, the file name stays. -->
<input type="file" name="photo" accept="image/*" />
<label class="mk-file"><span>Photo</span><input type="file" /></label>

<!-- A close button in the corner of a panel that is not a dialog. The
     panel is position: relative. Give it a label and your own handler. -->
<div style="position: relative">
  <button type="button" class="mk-icon-btn mk-close mk-corner" aria-label="Close">
    {{ @icons.Close() }}
  </button>
</div>
```

- A bare `select` has the same look, with low specificity (`:where()`), so a
  site rule can change it. Use the class `mk-select` for the look that holds.
- **Do not set `padding`, `background` or `appearance` on a select.** The
  class reserves the room of the arrow (`padding-inline-end`) with a doubled
  class rule. That holds only against class-level site rules. An ID rule, a
  rule with more specificity or a later rule with a `background` shorthand
  still removes the padding or the arrow. When a site adds the class, it
  deletes its own select padding, background and arrow rules.
- `mk-select` is `width: auto`. `mk-block` makes it full width.
- A dialog close button stays `mk-icon-btn mk-close` with `data-mk-close`.
  `mk-corner` is for a panel that is not a dialog. The icon has
  `aria-hidden`, so the button needs `aria-label`.

#### Settings forms

One set of classes for a card of settings, so a site never formats a switch, a
radio group or a nested option itself. A switch and a choice (a radio or a
checkbox in a label) have the same size and weight: 1rem, regular, in a 44px
row. Only a group title is bold.

Type scale of a settings card:

| Element                      | Size       | Weight |
| ---------------------------- | ---------- | ------ |
| `.mk-section > h2`           | 1.25rem    | 600    |
| `legend.mk-group-title`      | 1rem       | 600    |
| `.mk-switch`, `.mk-choice`   | 1rem       | 400    |
| `.mk-list-note` (help text)  | 0.85em     | 400    |

```html
<section class="mk-section">
  <h2>Archivist settings</h2>

  <!-- A switch, and the options that depend on it. -->
  <fieldset class="mk-group">
    <legend class="mk-group-title">Archivist</legend>
    <label class="mk-switch">
      <input type="checkbox" role="switch" name="archivist" checked data-mk-depends="archivist-opts" />
      <span>Enable Archivist</span>
    </label>
    <span class="mk-list-note">Reads your decks and keeps them up to date.</span>
    <!-- CSS cannot lock the options. data-mk-depends on the switch makes
         ui.js set disabled on this fieldset while the switch is off, so the
         keyboard and screen readers cannot use them. A server render of an
         off switch gives the fieldset disabled itself. A disabled fieldset
         greys by itself. mk-depends greys it with no disabled, and works
         with a note between the switch and the fieldset. -->
    <fieldset id="archivist-opts" class="mk-nested mk-depends">
      <legend class="mk-group-title">When a deck is rescanned</legend>
      <label class="mk-choice"><input type="radio" name="rescan" value="keep" checked /><span>Keep my edits</span></label>
      <label class="mk-choice"><input type="radio" name="rescan" value="replace" /><span>Replace them</span></label>
    </fieldset>
  </fieldset>

  <!-- A group of choices. -->
  <fieldset class="mk-group">
    <legend class="mk-group-title">How should empty slots be filled</legend>
    <label class="mk-choice"><input type="radio" name="fill" value="blank" checked /><span>Leave blank</span></label>
    <label class="mk-choice"><input type="checkbox" name="warn" /><span>Warn me</span></label>
  </fieldset>
</section>
```

- `mk-switch` and `mk-choice` are on the `label`. Put the text in a `span`.
  Put help text in a `mk-list-note` after the label.
- Items of a `mk-group` are indented by `0.75rem`; `mk-nested` in a group by
  `1.5rem` with a guide line. The indent is `margin-inline-start`, so it
  mirrors in RTL.
- Focus is the 2px primary outline. Forced colors use system colors.
- Do not set font size, weight, min-height or margins on these in a site.

### The keys

`ui.js` sets the standard keys. They do nothing while the reader types in a
field or a dialog is open.

| Key   | Action                                                             |
| ----- | ------------------------------------------------------------------ |
| `/`   | Go to the `[data-mk-search]` field (`Site.Search`).                |
| `?`   | Open the Help dialog.                                              |
| `r`   | Click the `[data-mk-random]` element (`Site.Random`).              |
| `t`   | Open the Theme dialog.                                             |
| `←`   | Follow the previous link of the date navigation.                   |
| `→`   | Follow the next link of the date navigation.                       |
| `Esc` | Close the menu or a dialog, or leave a field.                      |

A site can set its own function for a key in `globalThis.mklvUI.keys`, such
as `keys.r`. Before a dialog opens, `ui.js` sends `mklv:open` on the
document.

### The toasts

`globalThis.mklvUI.toast(message, { kind, ms })` shows a short message at the
bottom of the page. Use it for the result of an action, such as an error
from a request. Do not use it for text that the reader must keep.

- The message is a string or a node, such as a text with a link.
- The kind is `"info"` (the default) or `"error"`.
- An info toast closes after `ms`, 5000 by default.
- An error toast stays until the reader closes it, or until `ms` if the
  call gives it.
- The call returns a function that closes the toast.

Screen readers announce an info toast politely and an error toast at once.

```js
mklvUI.toast("Saved.");
mklvUI.toast(`Connect failed: ${err.message}`, { kind: "error" });
```

### The remove button

`globalThis.mklvUI.removeButton(label)` makes the remove button of an item,
such as the x of a chip. The button has the classes `mk-icon-btn mk-remove`
and the label as `aria-label` and `title`. CSS draws the x as an SVG mask,
so the mark is in the center of the circle. In a template, use
`<button type="button" class="mk-icon-btn mk-remove" aria-label="Remove X">`
with no text.

Do not use a text character, such as "×", as an icon. Its ink is off center
in most fonts.

### The 404 page

A 404 page is the main view of the site with a small "Page not found"
notice at the top. The URL stays the path that the reader asked for: there
is no redirect. `layout.NotFoundView(view)` serves the view with the status
1. Route the paths that no other route takes to it, with the home page as
the view:

```go
mux.Handle("GET /", layout.NotFoundView(http.HandlerFunc(home)))
```

- A view that writes 200 sends 404 in its place, with `Cache-Control:
  no-store`. Another status, such as a 500, stays.
- `Shell` adds the notice, the title "Page not found", a
  `<meta name="robots" content="noindex">` tag, and no canonical link.
- `views.js` posts `"notFound": true` with the first page view, so the
  counter does not count the 404 as a page.
- The handler writes the log line `page not found` with the path.
- `layout.IsNotFound(ctx)` tells a view that it serves a 404.

A site with a search gives the view the words of the path as the query, so
the page shows the likely matches. `layout.PathWords("/d/some-typo-name")`
gives `d some typo name`. Give it the part of the path after a route prefix.
It keeps letters and digits only, and at most 8 words and 80 characters. A
path that ends in a file extension, such as `/wp-login.php`, gives no words.

### The date navigation

`layout.DateNavBar` is the date navigation of a daily or weekly page:
`[‹] [calendar] [›] [Today] [Random]`. Today is always there, and it is off
on today's page, so nothing moves. The calendar opens in a popover.

`layout.NewCalendar` builds one month. `CalendarHooks` give the parts that
differ between the sites:

- `First` and `Last`: the range of days.
- `DayURL`: the page of a day, such as `/d/2026-12-03`, or of its week.
- `MonthURL`: the URL that gives one month as HTML.
  `layout.MonthHandler` serves it.
- `WeekStart`: the first day of each row, such as `time.Monday`. The
  default is Sunday.
- `Span`: the number of days from the selected day that the calendar marks,
  such as 7 for a weekly page. The default is 1.

Load `assets.Calendar`. Set `globalThis.mklvCalendar.status(day)` to give
the status of a day, such as `won`, `lost` or `playing`, from the storage
of the site. The CSS colors each status. Set the hook before
`assets.Calendar` runs: put the site script first in `Site.Scripts`.

The options of `DateNav`:

| Option        | Use                                                   |
| ------------- | ----------------------------------------------------- |
| `TodayLabel`  | The text of the Today button, such as `This week`.    |
| `RandomLabel` | The name of the Random button, such as `Random week`. |
| `RandomAttrs` | More attributes of the Random link, such as an action |
| `Legend`      | The status colors under the calendar                  |

The keys `←` and `→` follow the previous and the next link. Add them to
`Site.Shortcuts`, so the Help dialog lists them.

## Installed app

The `pwa` package serves one web app manifest for a family of sites on
subdomains. A manifest belongs to one origin, so the root site serves it and
lists the other origins in `scope_extensions`. Each other site serves the
association file for the app id.

```go
m := pwa.Manifest{ID: "/", Name: "KF Cards", StartURL: "/", Scope: "/", Icons: icons}
m.Extend("https://decks.example.com")
m.Shortcuts = []pwa.Shortcut{{Name: "Decks", URL: "/decks"}} // a redirect on the root site
mux.Handle("GET "+pwa.ManifestPath, m.Handler()) // the root site
mux.Handle("GET "+pwa.AssociationPath, pwa.Association(pwa.ID("https://example.com", "/"), "/")) // each other site
```

`Site.Install` adds the Install app item to the menu. A browser with
`navigator.install` installs the root app from any site. Other browsers follow
the link to the root site with `?install=1`. There a browser that sends
`beforeinstallprompt` (Chrome on a phone) gets the menu opened at the item, and
a tap on it shows the install prompt, because a prompt needs a tap. Any other
browser gets a toast with the way to install by hand. Safari and Firefox ignore `scope_extensions`, and
the manifest is not on mobile browsers either. The sites work there as before.
The item hides in the installed app.

The manifest colors are the same for every reader, because a browser fetches
the manifest without cookies. The `theme-color` tag of each page follows the
theme of the reader. A site other than the root must not link a manifest.

## Preview images

The `preview` package draws the preview images of a site in pure Go: the
link preview (`preview.OG`, 1200×630) for Discord, Slack, iMessage and X,
and a square tile (`preview.Square`, 600×600) for an index page.

```go
pal, _ := preview.PaletteOf(darkTheme.Colors)
img, err := preview.Render(preview.Spec{
    Title:    "Chains",
    Subtitle: "Sort 16 cards into 4 groups, daily",
    Footer:   "chains.example.com",
    Cards:    cards, // image.Image values, from preview.Fetch
    Palette:  pal,
}, preview.OG)
jpg, err := preview.JPEG(img, 150<<10)
```

| Field      | Use                                                           |
| ---------- | ------------------------------------------------------------- |
| `Title`    | The large text, one line. It shrinks to fit                   |
| `Subtitle` | Up to 3 lines under the title. A square image leaves it out   |
| `Footer`   | The small line at the bottom, such as the host                |
| `Logo`     | An image above the title of a wide image                      |
| `Cards`    | The images of the fan, 1 to 7. The middle one is on top       |
| `Art`      | A picture in place of the fan, drawn on a `Canvas`            |
| `Tiles`    | A row of letter tiles under the subtitle                      |
| `Backdrop` | An image under the background, darkened into the palette      |
| `Fonts`    | The title and text fonts. The default is Inter (OFL)          |

- A wide size puts the text at the left and the fan at the right. A square
  size puts the fan at the top and the title under it.
- `Render` depends only on the spec and the size. Draw the images at build
  time, or at run time with a cache and a versioned URL.
- `JPEG` takes the best quality under a byte limit. It returns
  `ErrTooLarge` if no quality fits.
- `Fetch` fails on a status other than 200, so an image never shows
  missing art. `Decode` reads WebP, PNG and JPEG.
- An `Art` draws in the art box with the parts of `Canvas`: `Card`, `Fan`,
  `Grid` (and `GridCells`), `Image`, `Box`, `Outline`, `Text`, `TextIn`,
  `Pill`, `Label` (a callout with a line to a pin), `Line`, `Dot` and
  `Arrow`. Sizes are in units of `Canvas.Scale`.
- `Cache` keeps the images that a site draws at run time, by key, such as a
  day. It does not keep a fallback.
- `RenderLayer` draws the art alone on a clear background. `Split` turns it
  into a JPEG of the colors and a PNG of the alpha. A page shows the JPEG
  with the PNG as its CSS mask over its own theme colors, so the picture
  follows the theme of the reader.

## Card peek

The `peek` package is the card view of an item, such as a card: the
picture, the title and the sections that a site turns on. A site shows it in
three places:

- The peek: a mouse hover that rests on a trigger, or a keyboard focus,
  shows the view next to the trigger.
- The dialog: a click on a `data-mk-peek-open` button, a tap or a long press
  opens the view in a modal dialog. `←`, `→` and a swipe step through the
  group. Esc, the close button and the backdrop close it.
- A panel of the site: the site puts `peek.Card` in its own container.

Load `assets.Peek` and `assets.PeekCSS` with the scripts and the styles of
the site. A trigger names its view with `data-mk-peek`: the ID of a
`peek.Template` on the page, or the URL of an HTML fragment that `peek.Card`
renders.

```templ
<li data-mk-peek="#peek-3" data-mk-peek-touch="tap">Troll</li>
@peek.Template("peek-3", peek.View{
    Title: "Troll",
    Image: peek.Image{URL: img},
    Sections: []templ.Component{
        peek.Line([]peek.Chip{{Text: "Brobnar"}, {Text: "Creature"}}),
        peek.Links([]peek.Link{{URL: page, Label: "Open the card page"}}),
    },
})
```

| Attribute            | Use                                                         |
| -------------------- | ----------------------------------------------------------- |
| `data-mk-peek`       | The view: `#<template id>`, or the URL of a fragment        |
| `data-mk-peek-img`   | An image that shows if the view does not load               |
| `data-mk-peek-open`  | A click opens the dialog. A value names another view        |
| `data-mk-peek-touch` | The touch gesture: `press` (the default), `tap` or `none`   |
| `data-mk-peek-group` | On a container: the dialog steps through the triggers in it |
|                      | by screen row; the value `document` keeps the HTML order    |
| `data-mk-peek-link`  | A link name: the URL has `?card=<name>` while the dialog    |
|                      | shows the view, and the page opens it when it loads         |

| Section   | Use                                                         |
| --------- | ----------------------------------------------------------- |
| `Line`    | A short line of values with icons, such as house · type     |
| `Facts`   | Rows of a label and a value                                 |
| `Text`    | The text, one paragraph for each line                       |
| `Flavor`  | The flavor text                                             |
| `Links`   | Links at the end, such as the page of the item. Peek hides  |
| `Heading` | The heading of a section of the site                        |
| `More`    | Sections for the dialog only, such as a list. Peek hides    |

- A site adds its own sections as templ components, such as the set list
  of a card gallery.
- A fragment URL on another host needs `Access-Control-Allow-Origin`.
- `globalThis.mklvPeek.open(source, trigger)` opens the dialog from a site
  script.

## Privacy policy and terms of use

The `legal` package has the privacy policy and the terms of use of a family of
sites. The package has the structure and the text that is true for each site on
this stack. The family gives its facts in a `legal.Config`:

```go
var Legal = must(legal.New(legal.Config{
    Name:        "example.com",
    Changed:     time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC),
    Sites:       []string{"example.com", "Lists"},
    Intro:       "One person makes and runs these sites.",
    Email:       "support@example.com",
    ThemeCookie: "ex-theme",
    Cookies:     []legal.Cookie{legal.TimeZoneCookie("Lists")},
    Storage:     []legal.Item{{Name: "Lists:", Text: "the order of a list in `list-order`."}},
    Accounts: &legal.Accounts{
        Host:         "login.example.com",
        Page:         "https://example.com/account",
        CookiePrefix: "ex_",
    },
    Sections: []legal.Section{{Title: "Extension", Body: extensionPrivacy()}},
    Terms:    []legal.Section{{Title: "A fan project", Body: fanProject()}},
}))
```

`Legal.Privacy(site, page)` and `Legal.Terms(site, page)` are whole pages in the
shell. Serve them at `legal.PrivacyPath` and `legal.TermsPath`. The pages link
their style sheet, so do not add it to `Site.Styles`.

- A part without a value does not show. `legal.New` fails if the config has no
  name, date, sites or email.
- In a text, a name in backticks shows as code. A section is a templ component,
  so it can have links and lists.
- `ThemeCookie` adds the row of the two theme cookies.
- `Accounts` adds the six cookies of the sign-in service, the sign-in state of
  `layout.Account` in the browser, and the sections about accounts.
- `PageViews` adds the text about the page view counter of the service.
- `legal.GateCookie` and `legal.TimeZoneCookie` are the rows of the `gate` and
  `localday` cookies.
- `legal.Page` gives another page of text the same style. The class
  `mk-legal-table` gives a table its box.
- The pages have no links at the end. Put the links to them in `About.Links` of
  the site.

The pages are not legal advice. Keep them true: change the config and `Changed`
in the same change as a new cookie, storage key or server data.

## Development

Run `mage ci:fix && mage ci:check`. It must print `ALL GREEN`.

The `.templ` files are in `icons`, `layout`, `legal` and `peek`. After a change to one, run `mage templ`
and commit the `_templ.go` files. `ci:check` fails if the generated code is
not current.
