package middleware

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestExecuteWithRetry(t *testing.T) {
	cfg := RetryConfig{
		MaxRetries:  2,
		BaseBackoff: 1 * time.Millisecond,
	}

	attempts := 0
	fn := func() (*http.Response, error) {
		attempts++
		if attempts < 3 {
			return nil, errors.New("temporary error")
		}
		return &http.Response{StatusCode: 200}, nil
	}

	resp, err := ExecuteWithRetry(cfg, fn)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("expected successful response on retry, got err: %v", err)
	}
	if attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", attempts)
	}
}
