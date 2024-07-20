package loadbalancer

import (
	"sync"
	"sync/atomic"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

// LeastConn load balancer routes traffic to targets with minimum active connections.
// Struct fields are ordered from largest byte size to smallest.
type LeastConn struct {
	mu          sync.RWMutex
	connections map[string]*int64
}

// NewLeastConn creates a new LeastConn instance.
func NewLeastConn() *LeastConn {
	return &LeastConn{
		connections: make(map[string]*int64),
	}
}

// Acquire increments the active connection counter for a target.
func (lc *LeastConn) Acquire(targetURL string) {
	lc.mu.Lock()
	counter, exists := lc.connections[targetURL]
	if !exists {
		var n int64
		counter = &n
		lc.connections[targetURL] = counter
	}
	lc.mu.Unlock()
	atomic.AddInt64(counter, 1)
}

// Release decrements the active connection counter for a target.
func (lc *LeastConn) Release(targetURL string) {
	lc.mu.RLock()
	counter, exists := lc.connections[targetURL]
	lc.mu.RUnlock()
	if exists && atomic.LoadInt64(counter) > 0 {
		atomic.AddInt64(counter, -1)
	}
}

// NextTarget returns the healthy target with the lowest active connections.
func (lc *LeastConn) NextTarget(targets []*router.Target) (*router.Target, error) {
	lc.mu.RLock()
	defer lc.mu.RUnlock()

	var selected *router.Target
	var minConn int64 = 1<<63 - 1

	for _, t := range targets {
		if !t.Healthy {
			continue
		}
		var active int64
		if counter, ok := lc.connections[t.RawURL]; ok {
			active = atomic.LoadInt64(counter)
		}
		if selected == nil || active < minConn {
			minConn = active
			selected = t
		}
	}

	if selected == nil {
		return nil, ErrNoHealthyTargets
	}
	return selected, nil
}
