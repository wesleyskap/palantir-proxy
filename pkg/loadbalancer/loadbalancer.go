package loadbalancer

import (
	"errors"
	"sync/atomic"

	"github.com/wesleylima/palantir-proxy/pkg/router"
)

var (
	// ErrNoHealthyTargets is returned when no backend targets are available.
	ErrNoHealthyTargets = errors.New("loadbalancer: no healthy targets available")
)

// Balancer defines the interface for selecting a target endpoint from a pool.
type Balancer interface {
	NextTarget(targets []*router.Target) (*router.Target, error)
}

// RoundRobinBalancer implements a thread-safe round-robin strategy.
// Struct fields are ordered from largest byte size to smallest.
type RoundRobinBalancer struct {
	counter uint64
}

// NewRoundRobinBalancer creates a new RoundRobinBalancer instance.
func NewRoundRobinBalancer() *RoundRobinBalancer {
	return &RoundRobinBalancer{
		counter: 0,
	}
}

// NextTarget selects the next healthy target using round-robin distribution.
func (b *RoundRobinBalancer) NextTarget(targets []*router.Target) (*router.Target, error) {
	healthy := b.filterHealthy(targets)
	if len(healthy) == 0 {
		return nil, ErrNoHealthyTargets
	}
	idx := atomic.AddUint64(&b.counter, 1) - 1
	return healthy[idx%uint64(len(healthy))], nil
}

func (b *RoundRobinBalancer) filterHealthy(targets []*router.Target) []*router.Target {
	healthy := make([]*router.Target, 0, len(targets))
	for _, t := range targets {
		if t.Healthy {
			healthy = append(healthy, t)
		}
	}
	return healthy
}
