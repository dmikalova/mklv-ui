// Package ratelimit puts the routes of a site behind the per-IP request
// limits, with the exempt paths that the sites share.
//
// The limiter is the one of project-standards web/ratelimit (its ADR 0010):
// a short bucket for bursts and an hourly bucket for crawlers. This package
// adds the paths that every mklv site exempts: the favicons and the link
// preview images, which chat apps fetch from a few shared IPs.
//
//	return ratelimit.Wrap(compress.Wrap(securityHeaders(mux), compress.Default))
//
// A site adds its own exempt paths as arguments:
//
//	ratelimit.Wrap(h, "/manifest.webmanifest")
//
// Bucket is a token bucket for each client IP for one action, such as a new
// random board or a feedback message. A site uses it for the actions that
// cost more than a page.
package ratelimit

import (
	"net/http"
	"slices"
	"sync"
	"time"

	base "github.com/dmikalova/project-standards/web/ratelimit"
	"golang.org/x/time/rate"
)

// DisableEnv is the environment variable that turns the request limit off:
// RATE_LIMIT_DISABLED=true.
const DisableEnv = base.DisableEnv

// SiteExempt holds the path prefixes that every site exempts, on top of the
// project-standards defaults (/static/, /health and /robots.txt).
var SiteExempt = []string{
	"/favicon",
	"/og.jpg",
	"/og/",
	"/manifest.webmanifest",
	"/pwa/",
	"/.well-known/",
}

// Config returns the project-standards default limits with the exempt paths
// of SiteExempt and extra.
func Config(extra ...string) base.Config {
	c := base.Default
	c.Exempt = slices.Concat(base.Default.Exempt, SiteExempt, extra)

	return c
}

// Wrap returns next behind the limits of Config(extra...). If
// RATE_LIMIT_DISABLED is true, it returns next.
func Wrap(next http.Handler, extra ...string) http.Handler {
	return base.Wrap(next, Config(extra...))
}

// ClientIP returns the IP of the client: the last X-Forwarded-For entry,
// which Cloud Run appends and a client cannot forge, or the host of the
// remote address.
func ClientIP(r *http.Request) string { return base.ClientIP(r) }

// maxClients bounds the clients of a Bucket. Past it, Allow forgets the
// clients whose buckets are full again.
const maxClients = 10_000

// Bucket is a token bucket for each client IP. Each instance counts on its
// own. The zero value is not usable: use NewBucket.
type Bucket struct {
	every time.Duration
	burst int

	mu      sync.Mutex
	clients map[string]*client
}

type client struct {
	lim  *rate.Limiter
	seen time.Time
}

// NewBucket returns a bucket of burst tokens for each IP. One token comes
// back each every.
func NewBucket(every time.Duration, burst int) *Bucket {
	return &Bucket{every: every, burst: burst, clients: map[string]*client{}}
}

// Allow takes n tokens from the bucket of ip at now, and reports whether
// the bucket had them. If it did not, it takes none.
func (b *Bucket) Allow(ip string, n int, now time.Time) bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	if len(b.clients) >= maxClients {
		full := b.every * time.Duration(b.burst)
		for k, c := range b.clients {
			if now.Sub(c.seen) > full {
				delete(b.clients, k)
			}
		}
	}

	c, ok := b.clients[ip]
	if !ok {
		c = &client{lim: rate.NewLimiter(rate.Every(b.every), b.burst)}
		b.clients[ip] = c
	}

	c.seen = now

	return c.lim.AllowN(now, n)
}

// AllowRequest takes one token from the bucket of the client of r.
func (b *Bucket) AllowRequest(r *http.Request, now time.Time) bool {
	return b.Allow(ClientIP(r), 1, now)
}
