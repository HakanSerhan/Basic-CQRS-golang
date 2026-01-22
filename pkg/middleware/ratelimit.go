package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/ecommerce-cqrs/pkg/errors"
)

// RateLimiter implements a token bucket rate limiter
type RateLimiter struct {
	mu       sync.Mutex
	buckets  map[string]*bucket
	rate     int           // tokens per interval
	interval time.Duration // refill interval
	burst    int           // max tokens
}

type bucket struct {
	tokens    int
	lastFill  time.Time
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(rate int, interval time.Duration, burst int) *RateLimiter {
	rl := &RateLimiter{
		buckets:  make(map[string]*bucket),
		rate:     rate,
		interval: interval,
		burst:    burst,
	}

	// Start cleanup goroutine
	go rl.cleanup()

	return rl
}

// Allow checks if a request is allowed for the given key
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	b, exists := rl.buckets[key]
	now := time.Now()

	if !exists {
		// Create new bucket
		rl.buckets[key] = &bucket{
			tokens:   rl.burst - 1,
			lastFill: now,
		}
		return true
	}

	// Calculate tokens to add based on time elapsed
	elapsed := now.Sub(b.lastFill)
	tokensToAdd := int(elapsed / rl.interval) * rl.rate

	if tokensToAdd > 0 {
		b.tokens += tokensToAdd
		if b.tokens > rl.burst {
			b.tokens = rl.burst
		}
		b.lastFill = now
	}

	if b.tokens > 0 {
		b.tokens--
		return true
	}

	return false
}

// cleanup removes stale buckets periodically
func (rl *RateLimiter) cleanup() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		rl.mu.Lock()
		threshold := time.Now().Add(-5 * time.Minute)
		for key, b := range rl.buckets {
			if b.lastFill.Before(threshold) {
				delete(rl.buckets, key)
			}
		}
		rl.mu.Unlock()
	}
}

// Middleware returns an HTTP middleware for rate limiting
func (rl *RateLimiter) Middleware(keyFunc func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := keyFunc(r)
			
			if !rl.Allow(key) {
				appErr := errors.NewAppError(
					"RATE_LIMIT_EXCEEDED",
					"rate limit exceeded, please try again later",
					http.StatusTooManyRequests,
					nil,
				)
				writeError(w, appErr)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// IPKeyFunc returns the client IP as the rate limit key
func IPKeyFunc(r *http.Request) string {
	// Check X-Forwarded-For header first
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		return xff
	}
	// Check X-Real-IP header
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	// Fall back to RemoteAddr
	return r.RemoteAddr
}

// UserKeyFunc returns the user ID as the rate limit key (requires authentication)
func UserKeyFunc(r *http.Request) string {
	claims, ok := GetUserFromContext(r.Context())
	if ok && claims.UserID != "" {
		return "user:" + claims.UserID
	}
	return IPKeyFunc(r)
}

// EndpointKeyFunc returns the endpoint + IP as the rate limit key
func EndpointKeyFunc(r *http.Request) string {
	return r.URL.Path + ":" + IPKeyFunc(r)
}


