package health

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/wesleylima/palantir-proxy/pkg/router"
)

// HealthChecker actively polls target endpoints to verify health.
// Struct fields ordered largest to smallest byte size for memory alignment.
type HealthChecker struct {
	client   *http.Client
	targets  []*router.Target
	stopCh   chan struct{}
	interval time.Duration
	timeout  time.Duration
	mu       sync.Mutex
}

// NewHealthChecker constructs a HealthChecker instance.
func NewHealthChecker(targets []*router.Target, interval, timeout time.Duration) *HealthChecker {
	return &HealthChecker{
		targets:  targets,
		interval: interval,
		timeout:  timeout,
		client:   &http.Client{Timeout: timeout},
		stopCh:   make(chan struct{}),
	}
}

// CheckTarget performs a single HTTP health check request against a target.
func (hc *HealthChecker) CheckTarget(target *router.Target) bool {
	req, err := http.NewRequestWithContext(context.Background(), "GET", target.RawURL, nil)
	if err != nil {
		target.Healthy = false
		return false
	}
	resp, err := hc.client.Do(req)
	if err != nil {
		target.Healthy = false
		return false
	}
	defer resp.Body.Close()
	healthy := resp.StatusCode >= 200 && resp.StatusCode < 400
	target.Healthy = healthy
	return healthy
}
