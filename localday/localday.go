// Package localday finds the date of a reader from the tz cookie.
//
// The script assets.TZ writes the IANA time zone name of the browser, such
// as "America/Los_Angeles", to the tz cookie. With data-domain set, one
// cookie serves every site of the domain. The server reads it to decide
// which date is today for that reader. A missing, long or unknown name
// means UTC.
//
// A page that depends on the cookie must vary by it. Call Vary on the
// response, so a cache does not give one zone's page to another zone.
//
// Latest is the latest date that has started somewhere on Earth, at UTC+14.
// A later date is in the future for every reader, so a site hides it.
package localday

import (
	"net/http"
	"net/url"
	"sync"
	"time"
)

// CookieName is the cookie that holds the IANA time zone name of the
// reader.
const CookieName = "tz"

// MaxNameLen bounds the zone name. The longest IANA name is about 30
// characters.
const MaxNameLen = 64

// firstZone is UTC+14, the zone where each date starts first.
var firstZone = time.FixedZone("UTC+14", 14*60*60)

// zones caches the loaded zones by name. It holds only valid names, so its
// size is bounded by the time zone database.
var zones sync.Map

// Zone returns the zone that the tz cookie of r names, or UTC.
func Zone(r *http.Request) *time.Location {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return time.UTC
	}

	return Parse(c.Value)
}

// Parse returns the zone that name names, or UTC when name is empty, longer
// than MaxNameLen or not in the time zone database. Parse decodes a
// percent-encoded name first. PathUnescape keeps a "+", as in "Etc/GMT+5".
func Parse(name string) *time.Location {
	if decoded, err := url.PathUnescape(name); err == nil {
		name = decoded
	}

	if name == "" || len(name) > MaxNameLen || name == "Local" {
		return time.UTC
	}

	if loc, ok := zones.Load(name); ok {
		if l, ok := loc.(*time.Location); ok {
			return l
		}
	}

	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}

	zones.Store(name, loc)

	return loc
}

// Today returns the date in loc at now, as 00:00 UTC on that date. It is
// never after Latest(now).
func Today(now time.Time, loc *time.Location) time.Time {
	today, latest := dateOf(now.In(loc)), Latest(now)
	if today.After(latest) {
		return latest
	}

	return today
}

// ForRequest returns the date of the reader of r at now, and adds Cookie to
// the Vary header of w.
func ForRequest(w http.ResponseWriter, r *http.Request, now time.Time) time.Time {
	Vary(w)

	return Today(now, Zone(r))
}

// Latest returns the latest date that has started somewhere on Earth: the
// date at UTC+14 at now, as 00:00 UTC on that date. A later date is in the
// future for every reader.
func Latest(now time.Time) time.Time { return dateOf(now.In(firstZone)) }

// Playable reports whether a site can show day: day is not before first and
// has started somewhere on Earth at now. A zero first has no lower bound.
func Playable(day, first, now time.Time) bool {
	return !day.Before(first) && !day.After(Latest(now))
}

// Vary adds Cookie to the Vary header of w. A page that depends on the tz
// cookie needs it.
func Vary(w http.ResponseWriter) { w.Header().Add("Vary", "Cookie") }

// dateOf returns the calendar date of t as 00:00 UTC on that date.
func dateOf(t time.Time) time.Time {
	y, m, d := t.Date()

	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}
