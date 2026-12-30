package ratelimit_test

import (
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/dmikalova/mklv-ui/ratelimit"
)

func ok(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) }

// TestWrap checks that one IP gets 429 after the burst, and that the exempt
// paths and other IPs still get through. It is the TestLimit of the sites.
func TestWrap(t *testing.T) {
	h := ratelimit.Wrap(http.HandlerFunc(ok), "/manifest.webmanifest")
	limits := ratelimit.Config("/manifest.webmanifest")

	send := func(path, ip string) int {
		r := httptest.NewRequest(http.MethodGet, path, nil)
		r.Header.Set("X-Forwarded-For", ip)

		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)

		return w.Code
	}

	for range limits.Burst {
		send("/", "203.0.113.1")
	}

	if got := send("/", "203.0.113.1"); got != http.StatusTooManyRequests {
		t.Errorf("over the burst: %d, want 429", got)
	}

	for _, p := range slices.Concat(
		limits.Exempt,
		[]string{"/favicon.svg", "/favicon/untamed-dark.svg", "/og/d/2026-12-01.png"},
	) {
		if got := send(p, "203.0.113.1"); got != http.StatusOK {
			t.Errorf("exempt %s: %d", p, got)
		}
	}

	if got := send("/", "203.0.113.2"); got != http.StatusOK {
		t.Errorf("another IP: %d", got)
	}
}

// TestConfig checks that Config keeps the default exempt paths and adds the
// shared and the extra ones.
func TestConfig(t *testing.T) {
	c := ratelimit.Config("/x")
	for _, p := range []string{"/static/", "/health", "/robots.txt", "/favicon", "/og.jpg", "/og/", "/manifest.webmanifest", "/pwa/", "/.well-known/", "/x"} {
		if !slices.Contains(c.Exempt, p) {
			t.Errorf("Exempt has no %s: %v", p, c.Exempt)
		}
	}

	if c.Burst == 0 || c.PerSecond == 0 || c.PerHour == 0 {
		t.Errorf("Config has no limits: %+v", c)
	}

	if slices.Contains(ratelimit.Config().Exempt, "/x") {
		t.Error("an extra path leaked into the next Config")
	}
}

func TestDisabled(t *testing.T) {
	t.Setenv(ratelimit.DisableEnv, "true")

	h := ratelimit.Wrap(http.HandlerFunc(ok))

	for i := range 500 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))

		if w.Code != http.StatusOK {
			t.Fatalf("request %d: %d", i, w.Code)
		}
	}
}

func TestClientIP(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Forwarded-For", "198.51.100.9, 203.0.113.7")

	if got := ratelimit.ClientIP(r); got != "203.0.113.7" {
		t.Errorf("ClientIP = %q, want the last entry", got)
	}
}

// TestBucket checks a burst, the refill and that IPs have their own buckets.
func TestBucket(t *testing.T) {
	b := ratelimit.NewBucket(time.Minute, 3)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	for i := range 3 {
		if !b.Allow("a", 1, now) {
			t.Fatalf("token %d refused", i)
		}
	}

	if b.Allow("a", 1, now) {
		t.Error("a fourth token in the burst")
	}

	if !b.Allow("b", 1, now) {
		t.Error("another IP was refused")
	}

	if !b.Allow("a", 1, now.Add(time.Minute)) {
		t.Error("no token after the refill time")
	}

	if b.Allow("a", 2, now.Add(time.Minute)) {
		t.Error("two tokens with one in the bucket")
	}

	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.Header.Set("X-Forwarded-For", "203.0.113.5")

	if !b.AllowRequest(r, now) {
		t.Error("AllowRequest refused a new IP")
	}
}

// TestBucketForgets checks that a full map forgets the idle clients.
func TestBucketForgets(t *testing.T) {
	b := ratelimit.NewBucket(time.Second, 1)
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

	for i := range 10_000 {
		b.Allow(strconv.Itoa(i), 1, now)
	}

	// "0" is idle for longer than a full refill, so the sweep forgets it and
	// it gets a full bucket.
	later := now.Add(time.Minute)
	if !b.Allow("new", 1, later) || !b.Allow("0", 1, later) {
		t.Error("an idle client was not forgotten")
	}
}
