package middleware

import (
	"math"
	"net/http"
	"time"
)

// RetryConfig holds exponential backoff parameters.
// Struct fields ordered largest to smallest byte size for memory alignment.
type RetryConfig struct {
	BaseBackoff time.Duration
	MaxRetries  int
}

// ExecuteWithRetry retries fn up to MaxRetries using exponential backoff.
func ExecuteWithRetry(cfg RetryConfig, fn func() (*http.Response, error)) (*http.Response, error) {
	var lastErr error
	var resp *http.Response

	for attempt := 0; attempt <= cfg.MaxRetries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(float64(cfg.BaseBackoff) * math.Pow(2, float64(attempt-1)))
			time.Sleep(backoff)
		}
		resp, lastErr = fn()
		if lastErr == nil && resp != nil && resp.StatusCode < 500 {
			return resp, nil
		}
	}
	return resp, lastErr
}
