package complete

import (
	"bytes"
	"context"
	"encoding/json"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/dop251/goja"

	"github.com/dmikalova/mklv-ui/assets"
)

// result is the answer of mklvComplete.suggest.
type result struct {
	Items []struct {
		Text   string `json:"text"`
		Insert string `json:"insert"`
		Note   string `json:"note"`
		Next   bool   `json:"next"`
		Num    bool   `json:"num"`
	} `json:"items"`
	Start int  `json:"start"`
	End   int  `json:"end"`
	Names bool `json:"names"`
}

func (r result) texts() []string {
	out := make([]string, len(r.Items))
	for i, it := range r.Items {
		out[i] = it.Text
	}

	return out
}

// engine runs complete.js without a page and returns its suggest.
func engine(t *testing.T) func(d Data, value string, caret int, names []string) result {
	t.Helper()

	src, err := fs.ReadFile(assets.FS, strings.TrimPrefix(JS, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	vm := goja.New()
	if _, err := vm.RunString(string(src)); err != nil {
		t.Fatal(err)
	}

	fn, ok := goja.AssertFunction(vm.Get("mklvComplete").ToObject(vm).Get("suggest"))
	if !ok {
		t.Fatal("mklvComplete.suggest is not a function")
	}

	stringify, _ := goja.AssertFunction(vm.Get("JSON").ToObject(vm).Get("stringify"))

	return func(d Data, value string, caret int, names []string) result {
		t.Helper()

		raw, err := json.Marshal(d)
		if err != nil {
			t.Fatal(err)
		}

		data, err := vm.RunString("(" + string(raw) + ")")
		if err != nil {
			t.Fatal(err)
		}

		nv := goja.Undefined()
		if names != nil {
			nv = vm.ToValue(names)
		}

		v, err := fn(goja.Undefined(), data, vm.ToValue(value), vm.ToValue(caret), nv)
		if err != nil {
			t.Fatal(err)
		}

		s, err := stringify(goja.Undefined(), v)
		if err != nil {
			t.Fatal(err)
		}

		var r result
		if err := json.Unmarshal([]byte(s.String()), &r); err != nil {
			t.Fatal(err)
		}

		return r
	}
}

var deckData = Data{
	Ops:   true,
	Names: "/names.txt",
	Fields: []Field{
		{Name: "house", Alias: "h", Desc: "House", List: true,
			Values: []string{"brobnar", "dis", "logos"},
			Labels: map[string]string{"brobnar": "Brobnar", "dis": "Dis", "logos": "Logos"}},
		{Name: "set", Alias: "s", Values: []string{"cota", "wc"},
			Labels: map[string]string{"cota": "Call of the Archons", "wc": "Worlds Collide"}},
		{Name: "card", Sub: true, Desc: "A card query"},
		{
			Name:    "type",
			Values:  []string{"creature", "action"},
			NumKeys: []string{"creature", "action"},
		},
		{Name: "mavericks", Alias: "mav", Num: true},
	},
}

// cardNames are sorted by the folded name, as a site gives them.
var cardNames = []string{"Æmber Imp", "Ammonia Clouds", "Libation", "Library Access", "Troll"}

// insert applies a suggestion to the value.
func insert(value string, r result, i int) string {
	return value[:r.Start] + r.Items[i].Insert + value[r.End:]
}

func TestSuggestFields(t *testing.T) {
	suggest := engine(t)

	r := suggest(deckData, "", 0, nil)
	if got := r.texts(); !slices.Equal(
		got,
		[]string{"house:", "set:", "card(", "type:", "mavericks:"},
	) {
		t.Errorf("empty field: %q", got)
	}

	r = suggest(deckData, "ho", 2, nil)
	if got := r.texts(); !slices.Equal(got, []string{"house:"}) || insert("ho", r, 0) != "house:" {
		t.Errorf("ho: %q", got)
	}

	// After a term the operators come first.
	r = suggest(deckData, "house:dis o", 11, nil)
	if got := r.texts(); len(got) == 0 || got[0] != "or" {
		t.Errorf("after a term: %q", got)
	}
}

func TestSuggestValues(t *testing.T) {
	suggest := engine(t)

	r := suggest(deckData, "house:b", 7, nil)
	if got := r.texts(); !slices.Equal(got, []string{"brobnar"}) ||
		insert("house:b", r, 0) != "house:brobnar" {
		t.Errorf("house:b: %q", got)
	}

	// A label matches: "worlds" finds wc. A negated term keeps its sign.
	r = suggest(deckData, "-s:worlds", 9, nil)
	if got := r.texts(); !slices.Equal(got, []string{"wc"}) ||
		insert("-s:worlds", r, 0) != "-s:wc" {
		t.Errorf("-s:worlds: %q %+v", got, r)
	}

	// A comma list completes the part after the last comma.
	r = suggest(deckData, "h:dis,lo", 8, nil)
	if insert("h:dis,lo", r, 0) != "h:dis,logos" {
		t.Errorf("comma list: %+v", r)
	}

	// The comparisons after a number field and after a key with a number.
	r = suggest(deckData, "mav:", 4, nil)
	if len(r.Items) != 7 || insert("mav:", r, 5) != "mav>=" {
		t.Errorf("mav: %q", r.texts())
	}

	r = suggest(deckData, "type:creature", 13, nil)
	if len(r.Items) != 7 || insert("type:creature", r, 5) != "type:creature>=" {
		t.Errorf("type:creature: %q", r.texts())
	}

	if r := suggest(deckData, "type:cr", 7, nil); len(r.Items) != 1 || !r.Items[0].Next {
		t.Errorf("a key with a number asks for the comparisons next: %+v", r)
	}
}

func TestSuggestNames(t *testing.T) {
	suggest := engine(t)

	// The names load once they are needed.
	if r := suggest(deckData, `card("lib`, 9, nil); !r.Names {
		t.Errorf("no name list: %+v", r)
	}

	v := `house:logos card("lib`
	r := suggest(deckData, v, len(v), cardNames)
	if got := r.texts(); !slices.Equal(got, []string{"Libation", "Library Access"}) {
		t.Errorf("names: %q", got)
	}

	if got := insert(v, r, 1); got != `house:logos card("Library Access"` {
		t.Errorf("insert: %q", got)
	}

	// A closing quote after the caret is replaced, not doubled.
	v = `card("lib") house:dis`
	r = suggest(deckData, v, 9, cardNames)
	if got := insert(v, r, 1); got != `card("Library Access") house:dis` {
		t.Errorf("insert before a quote: %q", got)
	}

	// Without a quote, a bare word gets a quoted name. Folding: "aem" finds
	// Æmber Imp.
	v = "card(aem"
	r = suggest(deckData, v, len(v), cardNames)
	if got := insert(v, r, 0); got != `card("Æmber Imp"` {
		t.Errorf("bare word: %q", got)
	}

	// A word start in the middle of a name matches after the starts.
	r = suggest(deckData, `card("clo`, 9, cardNames)
	if got := r.texts(); !slices.Equal(got, []string{"Ammonia Clouds"}) {
		t.Errorf("word start: %q", got)
	}

	// Names mode completes the whole field, without quotes.
	nd := Data{Mode: ModeNames, Names: "/names.txt"}
	r = suggest(nd, "tro", 3, cardNames)
	if got := insert("tro", r, 0); got != "Troll" {
		t.Errorf("names mode: %q", got)
	}
}

func TestBox(t *testing.T) {
	b := Box{ID: "q-ac", Data: Data{Fields: []Field{{Name: "x</script>"}}}}

	a := b.Attrs()
	for k, want := range map[string]string{
		"role": "combobox", "aria-controls": "q-ac", "aria-expanded": "false",
		"aria-autocomplete": "list", "data-mk-complete": "q-ac-data",
	} {
		if a[k] != want {
			t.Errorf("%s = %v, want %s", k, a[k], want)
		}
	}

	var buf bytes.Buffer
	if err := b.List().Render(context.Background(), &buf); err != nil {
		t.Fatal(err)
	}

	html := buf.String()
	for _, want := range []string{
		`<ul id="q-ac" class="mk-ac" role="listbox" aria-label="Suggestions" hidden></ul>`,
		`<script type="application/json" id="q-ac-data">`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("list has no %s: %s", want, html)
		}
	}

	if strings.Count(html, "</script>") != 1 {
		t.Errorf("the data can end the script: %s", html)
	}
}

func TestNames(t *testing.T) {
	n := NewNames([]string{"Troll", "", "Bad\nName", "Æmber Imp"})
	if !regexp.MustCompile(`^[0-9a-f]{10}$`).MatchString(n.Version()) {
		t.Errorf("version %q", n.Version())
	}

	rec := httptest.NewRecorder()
	n.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, n.URL("/names.txt"), nil))

	if rec.Body.String() != "Troll\nÆmber Imp\n" {
		t.Errorf("body %q", rec.Body.String())
	}

	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("versioned cache %q", cc)
	}

	rec = httptest.NewRecorder()
	n.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/names.txt?v=old", nil))

	if cc := rec.Header().Get("Cache-Control"); cc != cacheOther {
		t.Errorf("other cache %q", cc)
	}
}

// TestCSSUsesRoles checks that the list style has no color value, so it
// looks right in each theme and mode.
func TestCSSUsesRoles(t *testing.T) {
	css, err := fs.ReadFile(assets.FS, strings.TrimPrefix(CSS, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	if m := regexp.MustCompile(`#[0-9a-fA-F]{3,8}\b|rgba?\(|hsla?\(`).Find(css); m != nil {
		t.Errorf("complete.css has a color value: %s", m)
	}
}

func TestParen(t *testing.T) {
	src, err := fs.ReadFile(assets.FS, strings.TrimPrefix(JS, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	vm := goja.New()
	if _, err := vm.RunString(string(src)); err != nil {
		t.Fatal(err)
	}

	fn, ok := goja.AssertFunction(vm.Get("mklvComplete").ToObject(vm).Get("paren"))
	if !ok {
		t.Fatal("mklvComplete.paren is not a function")
	}

	// The | is the caret, and [ ] is a selection.
	tests := []struct{ in, key, want string }{
		{"card|", "(", "card(|)"},
		{"|", "(", "(|)"},
		{"a | b", "(", "a (|) b"},
		{"(a|)", "(", "(a(|))"},
		{"|abc", "(", ""},
		{`"a|"`, "(", ""},
		{"[a or b]", "(", "(a or b)|"},
		{"card(a|)", ")", "card(a)|"},
		{"card(a|", ")", ""},
		{"(a|))", ")", ""},
		{"card(|)", "Backspace", "card|"},
		{"card(|", "Backspace", ""},
		{"x|", "a", ""},
	}
	for _, tt := range tests {
		value, start, end := parseCaret(tt.in)

		v, err := fn(
			goja.Undefined(),
			vm.ToValue(value),
			vm.ToValue(start),
			vm.ToValue(end),
			vm.ToValue(tt.key),
		)
		if err != nil {
			t.Fatal(err)
		}

		got := ""
		if !goja.IsNull(v) {
			o := v.ToObject(vm)
			s, c := o.Get("value").String(), int(o.Get("caret").ToInteger())
			got = s[:c] + "|" + s[c:]
		}

		if got != tt.want {
			t.Errorf("paren(%q, %q) = %q, want %q", tt.in, tt.key, got, tt.want)
		}
	}
}

// parseCaret returns the value and the selection of a test text: "|" is
// the caret, and "[" and "]" are the ends of a selection.
func parseCaret(s string) (string, int, int) {
	if i := strings.Index(s, "|"); i >= 0 {
		return s[:i] + s[i+1:], i, i
	}

	i := strings.Index(s, "[")
	j := strings.Index(s, "]") - 1

	return strings.ReplaceAll(strings.ReplaceAll(s, "[", ""), "]", ""), i, j
}

// TestChipNames checks the fuzzy match of ModeChips: the start of the
// name first, then a word, a part and the letters in order, without the
// chosen names.
func TestChipNames(t *testing.T) {
	src, err := fs.ReadFile(assets.FS, strings.TrimPrefix(JS, assets.Prefix))
	if err != nil {
		t.Fatal(err)
	}

	vm := goja.New()
	if _, err := vm.RunString(string(src)); err != nil {
		t.Fatal(err)
	}

	fn, ok := goja.AssertFunction(vm.Get("mklvComplete").ToObject(vm).Get("chipNames"))
	if !ok {
		t.Fatal("mklvComplete.chipNames is not a function")
	}

	names := []string{
		"Anger",
		"Ammo Drop",
		"Æmber Imp",
		"Bumpsy",
		"Shadow of Dis",
		"Danger Zone",
		"Mangle",
	}

	tests := []struct {
		text string
		skip []string
		want []string
	}{
		{"ang", nil, []string{"Anger", "Mangle", "Danger Zone"}},
		{"ang", []string{"Anger"}, []string{"Mangle", "Danger Zone"}},
		{"aember", nil, []string{"Æmber Imp"}},
		{"sod", nil, []string{"Shadow of Dis"}},
		{"a", nil, []string{}},
		{"zzz", nil, []string{}},
	}

	for _, tt := range tests {
		v, err := fn(
			goja.Undefined(),
			vm.ToValue(names),
			vm.ToValue(tt.text),
			vm.ToValue(8),
			vm.ToValue(tt.skip),
		)
		if err != nil {
			t.Fatal(err)
		}

		var got []string
		if err := vm.ExportTo(v, &got); err != nil {
			t.Fatal(err)
		}

		if !slices.Equal(got, tt.want) {
			t.Errorf("chipNames(%q, skip %q) = %q, want %q", tt.text, tt.skip, got, tt.want)
		}
	}
}
