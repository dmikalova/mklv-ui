// Package static serves the static files of a site with versioned URLs.
//
// A site embeds its static directory and makes one Files value at start:
//
//	//go:embed static
//	var embedded embed.FS
//
//	var Files = static.New(must(fs.Sub(embedded, "static")),
//		static.Mount(assets.Prefix, assets.FS))
//
// Files.Asset("css/app.css") gives "/static/css/app.css?v=<hash>". The hash
// is a short SHA-256 of the file, so a deploy that changes a file changes
// its URL. Files.Handler serves the files under the base path:
//
//   - A URL with the current version of the file gets a cache lifetime of
//     one year, with "immutable".
//   - A URL without the version, or with an old version, gets one hour.
//   - A name that is not a file gets 404.
//
// Mount adds another file tree under a name prefix, such as the embedded
// assets of mklv-ui under "mklv-ui/". All the trees share one base path.
package static

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
)

// DefaultBase is the URL path that the files are under.
const DefaultBase = "/static/"

// Cache lifetimes. A URL with the file's current version never changes, so
// it is cached for a year. Any other URL gets an hour.
const (
	CacheVersioned = "public, max-age=31536000, immutable"
	CacheOther     = "public, max-age=3600"
)

// hashBytes is the number of SHA-256 bytes in a version: 10 hex digits.
const hashBytes = 5

// types holds the content types that the mime package does not know.
var types = map[string]string{
	".webmanifest": "application/manifest+json",
}

// file is one static file.
type file struct {
	fsys    fs.FS
	name    string // the name in fsys
	version string
	data    []byte
}

// Files is a set of static file trees under one base path.
type Files struct {
	base  string
	files map[string]file
}

// Option changes a Files value.
type Option func(*config)

type config struct {
	base   string
	mounts []mount
}

type mount struct {
	prefix string
	fsys   fs.FS
}

// Base sets the URL path of the files. It must start and end with "/". The
// default is DefaultBase.
func Base(p string) Option {
	return func(c *config) { c.base = p }
}

// Mount adds the files of fsys under the name prefix, such as "mklv-ui/".
// The prefix must end with "/".
func Mount(prefix string, fsys fs.FS) Option {
	return func(c *config) { c.mounts = append(c.mounts, mount{prefix: prefix, fsys: fsys}) }
}

// New reads every file of fsys and of the mounts, and returns the set. It
// panics if a path is not valid or if two trees have the same name: both are
// build mistakes.
func New(fsys fs.FS, opts ...Option) *Files {
	c := config{base: DefaultBase}
	for _, o := range opts {
		o(&c)
	}

	if !strings.HasPrefix(c.base, "/") || !strings.HasSuffix(c.base, "/") {
		panic(fmt.Sprintf("static: base %q must start and end with /", c.base))
	}

	f := &Files{base: c.base, files: map[string]file{}}

	f.add("", fsys)

	for _, m := range c.mounts {
		if m.prefix == "" || !strings.HasSuffix(m.prefix, "/") || strings.HasPrefix(m.prefix, "/") {
			panic(
				fmt.Sprintf(
					"static: mount prefix %q must end with / and not start with /",
					m.prefix,
				),
			)
		}

		f.add(m.prefix, m.fsys)
	}

	return f
}

// add reads every file of fsys under prefix.
func (f *Files) add(prefix string, fsys fs.FS) {
	if fsys == nil {
		return
	}

	err := fs.WalkDir(fsys, ".", func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}

		b, err := fs.ReadFile(fsys, name)
		if err != nil {
			return err
		}

		key := prefix + name
		if _, ok := f.files[key]; ok {
			return fmt.Errorf("two files are named %s", key)
		}

		f.files[key] = file{fsys: fsys, name: name, version: Version(b), data: b}

		return nil
	})
	if err != nil {
		panic("static: " + err.Error())
	}
}

// Version returns the version of a file with the contents b: a short
// SHA-256 hash. Asset puts it in the URL. A package that makes files in
// memory, such as theme, uses it to link one of its files from another one.
func Version(b []byte) string {
	sum := sha256.Sum256(b)

	return hex.EncodeToString(sum[:hashBytes])
}

// Asset returns the URL of file name, with its version. For a name that is
// not a file, the URL has no version.
func (f *Files) Asset(name string) string {
	v, ok := f.files[name]
	if !ok {
		return f.base + name
	}

	return f.base + name + "?v=" + v.version
}

// HasAsset reports whether file name exists.
func (f *Files) HasAsset(name string) bool {
	_, ok := f.files[name]

	return ok
}

// Bytes returns the contents of file name, and false if it is not a file.
// The layout package uses it to put a small file in the page. Do not change
// the bytes.
func (f *Files) Bytes(name string) ([]byte, bool) {
	v, ok := f.files[name]

	return v.data, ok
}

// Version returns the version of file name, or "".
func (f *Files) Version(name string) string {
	return f.files[name].version
}

// Base returns the URL path of the files, such as "/static/".
func (f *Files) Base() string { return f.base }

// Handler serves the files. Route the base path to it:
//
//	mux.Handle("GET /static/", files.Handler())
func (f *Files) Handler() http.Handler {
	return http.StripPrefix(
		f.base,
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")

			v, ok := f.files[name]
			if !ok {
				http.NotFound(w, r)

				return
			}

			if r.URL.Query().Get("v") == v.version {
				w.Header().Set("Cache-Control", CacheVersioned)
			} else {
				w.Header().Set("Cache-Control", CacheOther)
			}

			serve(w, r, v)
		}),
	)
}

// File serves file name at a fixed URL, such as /favicon.svg, /og.jpg or
// /manifest.webmanifest. A fixed URL stays the same across deploys, so it
// gets the short cache lifetime. File panics if name is not a file: that is
// a build mistake.
//
//	mux.Handle("GET /favicon.svg", files.File("img/favicon.svg"))
func (f *Files) File(name string) http.Handler {
	v, ok := f.files[name]
	if !ok {
		panic("static: no file " + name)
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", CacheOther)
		serve(w, r, v)
	})
}

// serve writes one file. It sets the content type of the names that the
// mime package does not know. http.ServeFileFS keeps a set content type.
func serve(w http.ResponseWriter, r *http.Request, v file) {
	if t := ContentType(v.name); t != "" {
		w.Header().Set("Content-Type", t)
	}

	http.ServeFileFS(w, r, v.fsys, v.name)
}

// ContentType returns the content type of a file name from its extension,
// or "" if the extension is not known.
func ContentType(name string) string {
	ext := strings.ToLower(path.Ext(name))
	if t, ok := types[ext]; ok {
		return t
	}

	return mime.TypeByExtension(ext)
}
