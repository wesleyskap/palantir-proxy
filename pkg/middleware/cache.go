package middleware

import (
	"sync"
	"time"
)

// CacheItem represents a cached HTTP response payload.
// Struct fields are ordered from largest byte size to smallest.
type CacheItem struct {
	expiresAt time.Time
	body      []byte
	headers   map[string][]string
	status    int
}

// CacheStore holds in-memory HTTP response caches.
// Struct fields are ordered from largest byte size to smallest.
type CacheStore struct {
	mu    sync.RWMutex
	items map[string]*CacheItem
	ttl   time.Duration
}

// NewCacheStore initializes a thread-safe CacheStore.
func NewCacheStore(ttl time.Duration) *CacheStore {
	return &CacheStore{
		items: make(map[string]*CacheItem),
		ttl:   ttl,
	}
}

// Get retrieves a cached item if it has not expired.
func (cs *CacheStore) Get(key string) (*CacheItem, bool) {
	cs.mu.RLock()
	item, ok := cs.items[key]
	cs.mu.RUnlock()
	if !ok || time.Now().After(item.expiresAt) {
		return nil, false
	}
	return item, true
}

// Set stores an HTTP response item into cache.
func (cs *CacheStore) Set(key string, status int, headers map[string][]string, body []byte) {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	cs.items[key] = &CacheItem{
		status:    status,
		headers:   headers,
		body:      body,
		expiresAt: time.Now().Add(cs.ttl),
	}
}
