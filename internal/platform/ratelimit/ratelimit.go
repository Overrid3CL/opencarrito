package ratelimit

import (
	"net/http"
	"time"

	"github.com/Overrid3CL/opencarrito/internal/platform/clientip"
	appmw "github.com/Overrid3CL/opencarrito/internal/platform/middleware"
	"github.com/go-chi/httprate"
)

// KeyFunc derives the bucket key of a request. Returning "" makes the limiter
// fall back to the client IP so that a request is never left unlimited.
type KeyFunc func(r *http.Request) string

// Limiter provides HTTP middleware for request rate limiting.
type Limiter interface {
	// Limit throttles per client IP (HTML/Inertia surface). On excess it renders
	// the Inertia "too many requests" page.
	Limit(perMin int, window time.Duration) func(http.Handler) http.Handler
	// LimitBy throttles per an arbitrary key (e.g. API key id) and lets the
	// caller render the 429 (e.g. as JSON). A nil onLimit uses the Inertia page.
	LimitBy(perMin int, window time.Duration, key KeyFunc, onLimit http.HandlerFunc) func(http.Handler) http.Handler
}

// Memory uses an in-process per-IP bucket (httprate).
type Memory struct{}

func NewMemory() Memory { return Memory{} }

func (Memory) Limit(perMin int, window time.Duration) func(http.Handler) http.Handler {
	return httprate.Limit(perMin, window,
		httprate.WithLimitHandler(appmw.RateLimitHandler),
		// Key by the Cloudflare-derived client IP instead of the spoofable
		// X-Forwarded-For that WithKeyByRealIP trusts (AC-RL-01).
		httprate.WithKeyFuncs(ipKey),
	)
}

func (Memory) LimitBy(perMin int, window time.Duration, key KeyFunc, onLimit http.HandlerFunc) func(http.Handler) http.Handler {
	return httprate.Limit(perMin, window, keyedOptions(key, onLimit)...)
}

func ipKey(r *http.Request) (string, error) { return clientip.From(r), nil }

// keyedOptions builds the httprate options shared by the memory and Postgres
// LimitBy implementations.
func keyedOptions(key KeyFunc, onLimit http.HandlerFunc) []httprate.Option {
	if onLimit == nil {
		onLimit = appmw.RateLimitHandler
	}
	return []httprate.Option{
		httprate.WithLimitHandler(onLimit),
		httprate.WithKeyFuncs(func(r *http.Request) (string, error) {
			if key != nil {
				if k := key(r); k != "" {
					return "k:" + k, nil
				}
			}
			return "ip:" + clientip.From(r), nil
		}),
	}
}
