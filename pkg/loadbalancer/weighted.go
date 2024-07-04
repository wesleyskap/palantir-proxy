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
