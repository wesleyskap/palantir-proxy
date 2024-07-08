package loadbalancer

import (
	"sync"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

// WeightedRoundRobin distributes requests proportionally to target weights.
// Struct fields are ordered from largest byte size to smallest.
type WeightedRoundRobin struct {
	mu            sync.Mutex
	currentWeight map[string]int64
}

// NewWeightedRoundRobin creates a new WeightedRoundRobin load balancer.
func NewWeightedRoundRobin() *WeightedRoundRobin {
	return &WeightedRoundRobin{
		currentWeight: make(map[string]int64),
	}
}

// NextTarget selects the best target based on smooth weighted round-robin distribution.
func (w *WeightedRoundRobin) NextTarget(targets []*router.Target) (*router.Target, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	healthy := make([]*router.Target, 0, len(targets))
	var totalWeight int64
	for _, t := range targets {
		if t.Healthy {
			healthy = append(healthy, t)
			totalWeight += t.Weight
		}
	}
	if len(healthy) == 0 {
		return nil, ErrNoHealthyTargets
	}

	var best *router.Target
	var bestWeight int64 = -1 << 63

	for _, t := range healthy {
		w.currentWeight[t.RawURL] += t.Weight
		if w.currentWeight[t.RawURL] > bestWeight {
			bestWeight = w.currentWeight[t.RawURL]
			best = t
		}
	}

	if best != nil {
		w.currentWeight[best.RawURL] -= totalWeight
	}
	return best, nil
}
