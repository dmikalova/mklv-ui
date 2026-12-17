package assets_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/dop251/goja"

	"github.com/dmikalova/mklv-ui/assets"
)

// accountPage is the page that account.js sees: the cookie, the answers of
// the service and the state from the server.
type accountPage struct {
	hint    string
	cookie  string
	answers []string
	server  string
	// after runs on the page after the script and its promises.
	after string
}

// accountRun is what account.js did on the page.
type accountRun struct {
	Fetches []string `json:"fetches"`
	Cookies []string `json:"cookies"`
	Applied []string `json:"applied"`
	// Events are the settings of each "mklv:account" event, as JSON.
	Events []string `json:"events"`
	// Themes are the calls of the theme script: "theme:x" and "mode:x".
	Themes []string `json:"themes"`
	// Bodies are the bodies of the fetches that have one.
	Bodies []string `json:"bodies"`
}

// runAccount runs account.js on a fake page on decks.example.com and waits
// for its promises.
func runAccount(t *testing.T, p accountPage) accountRun {
	t.Helper()

	setup := `
var answers = ` + jsonOf(t, p.answers) + `;
var run = { fetches: [], cookies: [], applied: [], events: [], themes: [], bodies: [] };
var listeners = {};
function CustomEvent(type, init) { this.type = type; this.detail = init && init.detail; }
globalThis.mklvTheme = {
  get: function () { return "default"; },
  getMode: function () { return "system"; },
  set: function (n) { run.themes.push("theme:" + n); },
  setMode: function (m) { run.themes.push("mode:" + m); },
};
var location = { hostname: "decks.example.com", protocol: "https:", href: "https://decks.example.com/" };
var item = { dataset: { me: "https://login.example.com/api/me", refresh: "https://login.example.com/refresh" } };
if (` + jsonOf(t, p.hint) + `) item.dataset.hint = ` + jsonOf(t, p.hint) + `;
var document = {
  get cookie() { return ` + jsonOf(t, p.cookie) + `; },
  set cookie(v) { run.cookies.push(v); },
  querySelector: function (s) { return s === "[data-mk-account]" ? item : null; },
  addEventListener: function (type, fn) { (listeners[type] = listeners[type] || []).push(fn); },
  dispatchEvent: function (e) {
    if (e.type === "mklv:account") run.events.push(JSON.stringify(e.detail.settings));
    (listeners[e.type] || []).forEach(function (fn) { fn(e); });
  },
};
var shown = ` + p.server + `;
var window = { mkAccount: {
  apply: function (st) { shown = st; run.applied.push(st && st.in ? "in" : "out"); },
  read: function () { return null; },
  write: function () {},
  clear: function () {},
  shown: function () { return shown; },
} };
function fetch(url, init) {
  run.fetches.push(url);
  if (init && init.body) run.bodies.push(init.method + " " + init.body);
  var a = JSON.parse(answers.shift() || '{"status":503}');
  return Promise.resolve({
    status: a.status,
    ok: a.status >= 200 && a.status < 300,
    json: function () { return Promise.resolve(a.body || {}); },
  });
}
`

	vm := goja.New()
	if _, err := vm.RunString(setup); err != nil {
		t.Fatal(err)
	}

	if _, err := vm.RunString(read(t, assets.Account)); err != nil {
		t.Fatal(err)
	}

	if p.after != "" {
		if _, err := vm.RunString(p.after); err != nil {
			t.Fatal(err)
		}
	}

	out, err := vm.RunString(`JSON.stringify(run)`)
	if err != nil {
		t.Fatal(err)
	}

	var r accountRun
	if err := json.Unmarshal([]byte(out.String()), &r); err != nil {
		t.Fatal(err)
	}

	return r
}

func jsonOf(t *testing.T, v any) string {
	t.Helper()

	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

const (
	meOK      = `{"status":200,"body":{"user":{"name":"Ann"}}}`
	meOut     = `{"status":401,"body":{"error":"signed_out"}}`
	meExpired = `{"status":401,"body":{"error":"expired"}}`
	refreshNo = `{"status":401}`
)

// TestAccountScriptHint checks the hint cookie in account.js: without it, a
// signed-out page sends the service no request; with it, the script asks;
// a 401 answer signs the reader out and expires the hint.
func TestAccountScriptHint(t *testing.T) {
	t.Parallel()

	drop := []string{
		"kf_signed_in=; Max-Age=0; Path=/; Secure",
		"kf_signed_in=; Max-Age=0; Path=/; Domain=decks.example.com; Secure",
		"kf_signed_in=; Max-Age=0; Path=/; Domain=example.com; Secure",
	}

	tests := []struct {
		name    string
		page    accountPage
		fetches int
		cookies []string
		applied []string
	}{
		{
			name:    "no hint configured asks",
			page:    accountPage{cookie: "tz=UTC", answers: []string{meOut}, server: "null"},
			fetches: 1,
			applied: []string{"out"},
		},
		{
			name:    "hint missing sends no request",
			page:    accountPage{hint: "kf_signed_in", cookie: "tz=UTC", server: "null"},
			applied: []string{"out"},
		},
		{
			name: "hint missing with a signed-in server state asks",
			page: accountPage{
				hint:    "kf_signed_in",
				answers: []string{meOK},
				server:  `{"v":1,"in":true,"name":"Ann"}`,
			},
			fetches: 1,
			applied: []string{"in"},
		},
		{
			name: "hint present asks",
			page: accountPage{
				hint:    "kf_signed_in",
				cookie:  "tz=UTC; kf_signed_in=1",
				answers: []string{meOK},
				server:  "null",
			},
			fetches: 1,
			applied: []string{"in"},
		},
		{
			name: "hint present and 401 signs out and drops the hint",
			page: accountPage{
				hint:    "kf_signed_in",
				cookie:  "kf_signed_in=1",
				answers: []string{meOut},
				server:  "null",
			},
			fetches: 1,
			cookies: drop,
			applied: []string{"out"},
		},
		{
			name: "hint present and a failed refresh signs out and drops the hint",
			page: accountPage{
				hint:    "kf_signed_in",
				cookie:  "kf_signed_in=1",
				answers: []string{meExpired, refreshNo},
				server:  "null",
			},
			fetches: 2,
			cookies: drop,
			applied: []string{"out"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			r := runAccount(t, tt.page)
			if len(r.Fetches) != tt.fetches {
				t.Errorf("fetches %v, want %d", r.Fetches, tt.fetches)
			}

			if !slices.Equal(r.Cookies, tt.cookies) {
				t.Errorf("cookies %q, want %q", r.Cookies, tt.cookies)
			}

			if !slices.Equal(r.Applied, tt.applied) {
				t.Errorf("applied %v, want %v", r.Applied, tt.applied)
			}

			for _, c := range r.Cookies {
				if !strings.HasPrefix(c, "kf_signed_in=; Max-Age=0;") {
					t.Errorf("cookie write %q is not an expiry of the hint", c)
				}
			}
		})
	}
}

// TestAccountScriptSettings checks that account.js tells the page the
// settings of the reader, applies a saved theme, and saves a setting of a
// signed-in reader only.
func TestAccountScriptSettings(t *testing.T) {
	t.Parallel()

	in := runAccount(t, accountPage{
		answers: []string{
			`{"status":200,"body":{"user":{"name":"Ann"},` +
				`"settings":{"theme":"dis","mode":"dark","gallery.intro":"seen"}}}`,
			`{"status":200,"body":{}}`,
		},
		server: "null",
		after: `globalThis.mklvAccount.save("gallery.intro", "seen");
globalThis.mklvAccount.save("gallery.intro", "always");`,
	})

	if !slices.Equal(in.Themes, []string{"theme:dis", "mode:dark"}) {
		t.Errorf("themes %v", in.Themes)
	}

	if len(in.Events) != 1 || !strings.Contains(in.Events[0], `"theme":"dis"`) {
		t.Errorf("events %v", in.Events)
	}

	// The same value is not saved again; a new one is.
	want := []string{`PUT {"key":"gallery.intro","value":"always"}`}
	if !slices.Equal(in.Bodies, want) {
		t.Errorf("bodies %v, want %v", in.Bodies, want)
	}

	if in.Fetches[len(in.Fetches)-1] != "https://login.example.com/api/me/settings" {
		t.Errorf("fetches %v", in.Fetches)
	}

	out := runAccount(t, accountPage{
		answers: []string{meOut},
		server:  "null",
		after:   `globalThis.mklvAccount.save("gallery.intro", "always");`,
	})

	if !slices.Equal(out.Events, []string{"{}"}) || len(out.Bodies) != 0 || len(out.Themes) != 0 {
		t.Errorf("signed out: events %v, bodies %v, themes %v", out.Events, out.Bodies, out.Themes)
	}
}
