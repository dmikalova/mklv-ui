package localday_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/localday"
)

func request(cookie string) *http.Request {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	if cookie != "" {
		r.AddCookie(&http.Cookie{Name: localday.CookieName, Value: cookie})
	}

	return r
}

func TestZone(t *testing.T) {
	cases := []struct {
		cookie string
		want   string
	}{
		{"", "UTC"},
		{"Pacific/Kiritimati", "Pacific/Kiritimati"},
		{"Pacific/Pago_Pago", "Pacific/Pago_Pago"},
		{"America/Los_Angeles", "America/Los_Angeles"},
		{"America%2FLos_Angeles", "America/Los_Angeles"},
		{"Etc/GMT+5", "Etc/GMT+5"},
		{"Not/A_Zone", "UTC"},
		{"Local", "UTC"},
		{"../../etc/passwd", "UTC"},
		{"%zz", "UTC"},
		{"America/" + strings.Repeat("x", 60), "UTC"},
	}

	for _, c := range cases {
		if got := localday.Zone(request(c.cookie)).String(); got != c.want {
			t.Errorf("Zone(tz=%q) = %s, want %s", c.cookie, got, c.want)
		}
	}
}

func date(t *testing.T, s string) time.Time {
	t.Helper()

	d, err := time.Parse(time.DateOnly, s)
	if err != nil {
		t.Fatal(err)
	}

	return d
}

func TestToday(t *testing.T) {
	// 11:00 UTC on 2026-11-25 is 01:00 on the 26th at UTC+14 and 00:00 on the
	// 25th at UTC-11.
	at := time.Date(2026, 11, 25, 11, 0, 0, 0, time.UTC)

	cases := []struct {
		zone string
		now  time.Time
		want string
	}{
		{"UTC", at, "2026-11-25"},
		{"Pacific/Kiritimati", at, "2026-11-26"},
		{"Pacific/Pago_Pago", at, "2026-11-25"},
		{"Pacific/Pago_Pago", at.Add(-time.Second), "2026-11-24"},
		{"Pacific/Kiritimati", at.Add(-time.Hour - time.Second), "2026-11-25"},
		{"Pacific/Kiritimati", at.Add(-time.Hour), "2026-11-26"},
	}

	for _, c := range cases {
		loc := localday.Parse(c.zone)
		if got := localday.Today(c.now, loc); !got.Equal(date(t, c.want)) {
			t.Errorf("Today(%s, %s) = %s, want %s", c.now, c.zone, got, c.want)
		}
	}

	// No real zone is ahead of UTC+14, so a made-up zone further ahead is
	// held to the UTC+14 date.
	ahead := time.FixedZone("UTC+15", 15*60*60)
	if got := localday.Today(time.Date(2026, 11, 25, 9, 30, 0, 0, time.UTC), ahead); !got.Equal(
		date(t, "2026-11-25"),
	) {
		t.Errorf("Today at UTC+15 = %s, want the UTC+14 date 2026-11-25", got)
	}
}

// TestLatest pins the UTC+14 boundary: a date starts there at 10:00 UTC the
// day before.
func TestLatest(t *testing.T) {
	before := localday.Latest(time.Date(2026, 11, 25, 9, 59, 59, 0, time.UTC))
	if !before.Equal(date(t, "2026-11-25")) {
		t.Errorf("Latest before 10:00 UTC = %s, want 2026-11-25", before)
	}

	at := localday.Latest(time.Date(2026, 11, 25, 10, 0, 0, 0, time.UTC))
	if !at.Equal(date(t, "2026-11-26")) {
		t.Errorf("Latest at 10:00 UTC = %s, want 2026-11-26", at)
	}
}

// TestZoneChains holds the cases of the chains copy, with the escaped names
// that another site can write.
func TestZoneChains(t *testing.T) {
	cases := map[string]string{
		"Pacific%2FPago_Pago":   "Pacific/Pago_Pago",
		"Etc%2FGMT%2B5":         "Etc/GMT+5",
		strings.Repeat("A", 65): "UTC",
	}

	for in, want := range cases {
		if got := localday.Parse(in).String(); got != want {
			t.Errorf("Parse(%.20q) = %s, want %s", in, got, want)
		}
	}

	// The second call comes from the cache.
	if got := localday.Parse("Pacific/Pago_Pago").String(); got != "Pacific/Pago_Pago" {
		t.Errorf("cached Parse = %s", got)
	}
}

// TestPlayable pins the future rule of chains and bingo: a day opens when it
// starts at UTC+14, and no day before first opens.
func TestPlayable(t *testing.T) {
	first := date(t, "2018-11-15")
	day := date(t, "2026-12-01")

	// 09:59 UTC is 23:59 at UTC+14. 10:00 UTC is 00:00 of the next day there.
	before := time.Date(2026, 11, 30, 9, 59, 0, 0, time.UTC)
	after := time.Date(2026, 11, 30, 10, 0, 0, 0, time.UTC)

	if localday.Playable(day, first, before) {
		t.Error("a day is playable before it starts at UTC+14")
	}

	if !localday.Playable(day, first, after) {
		t.Error("a day is not playable after it starts at UTC+14")
	}

	if localday.Playable(date(t, "2018-11-14"), first, after) {
		t.Error("a day before first is playable")
	}

	if !localday.Playable(date(t, "2001-01-01"), time.Time{}, after) {
		t.Error("a zero first is a bound")
	}
}

// TestForRequest checks the date of a request and the Vary header.
func TestForRequest(t *testing.T) {
	// 05:00 UTC on 2026-11-30 is the evening of 2026-11-29 in Pago Pago.
	now := time.Date(2026, 11, 30, 5, 0, 0, 0, time.UTC)

	cases := map[string]string{
		"":                  "2026-11-30",
		"Pacific/Pago_Pago": "2026-11-29",
		"Etc/GMT+6":         "2026-11-29",
		"Etc/GMT+5":         "2026-11-30",
	}

	for tz, want := range cases {
		w := httptest.NewRecorder()
		if got := localday.ForRequest(w, request(tz), now); !got.Equal(date(t, want)) {
			t.Errorf("ForRequest(tz=%q) = %s, want %s", tz, got, want)
		}

		if got := w.Header().Get("Vary"); got != "Cookie" {
			t.Errorf("Vary = %q, want Cookie", got)
		}
	}
}
