package middleware

import (
	"errors"
	"net/http"
	"sync"
	"time"
)

var (
	// ErrRateLimitExceeded is returned when client exceeds allowed rate.
	ErrRateLimitExceeded = errors.New("ratelimit: maximum request rate exceeded")
)

// RateLimiter manages token bucket rate limits per client key.
// Struct fields ordered largest to smallest byte size for memory alignment.
type RateLimiter struct {
	buckets  map[string]*tokenBucket
	refill   time.Duration
	capacity int64
	mu       sync.Mutex
}

type tokenBucket struct {
	lastRefill time.Time
	tokens     int64
}

// NewRateLimiter creates a RateLimiter with specified capacity and refill window.
func NewRateLimiter(capacity int64, refillWindow time.Duration) *RateLimiter {
	return &RateLimiter{
		capacity: capacity,
		refill:   refillWindow,
		buckets:  make(map[string]*tokenBucket),
	}
}

// Allow checks if client key has tokens available.
func (rl *RateLimiter) Allow(key string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	b, exists := rl.buckets[key]
	if !exists {
		rl.buckets[key] = &tokenBucket{
			tokens:     rl.capacity - 1,
			lastRefill: now,
		}
		return true
	}

	if now.Sub(b.lastRefill) >= rl.refill {
		b.tokens = rl.capacity
		b.lastRefill = now
	}

	if b.tokens <= 0 {
		return false
	}

	b.tokens--
	return true
}

// Middleware wraps an http.Handler with rate limiting logic.
func (rl *RateLimiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := r.RemoteAddr
		if !rl.Allow(ip) {
			http.Error(w, ErrRateLimitExceeded.Error(), http.StatusTooManyRequests)
			return
		}
		next.ServeHTTP(w, r)
	})
}
