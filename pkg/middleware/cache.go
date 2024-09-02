package middleware

import (
	"bytes"
	"net/http"
	"strings"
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

// CacheStore holds in-memory HTTP response caches with automatic memory reclamation.
// Struct fields are ordered from largest byte size to smallest.
type CacheStore struct {
	mu    sync.RWMutex
	items map[string]*CacheItem
	ttl   time.Duration
}

// NewCacheStore initializes a thread-safe CacheStore.
func NewCacheStore(ttl time.Duration) *CacheStore {
	cs := &CacheStore{
		items: make(map[string]*CacheItem),
		ttl:   ttl,
	}
	return cs
}

// PurgeExpired reclaims memory by deleting all expired cache keys.
func (cs *CacheStore) PurgeExpired() int {
	cs.mu.Lock()
	defer cs.mu.Unlock()
	now := time.Now()
	purged := 0
	for k, item := range cs.items {
		if now.After(item.expiresAt) {
			delete(cs.items, k)
			purged++
		}
	}
	return purged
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

type responseCaptureWriter struct {
	http.ResponseWriter
	body   *bytes.Buffer
	status int
}

func (w *responseCaptureWriter) WriteHeader(status int) {
	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

func (w *responseCaptureWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

// Middleware creates an HTTP middleware caching GET and HEAD requests with Cache-Control support.
func (cs *CacheStore) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cc := r.Header.Get("Cache-Control")
		if strings.Contains(cc, "no-cache") || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			next.ServeHTTP(w, r)
			return
		}

		key := r.Method + ":" + r.URL.RequestURI()
		if item, hit := cs.Get(key); hit {
			for k, values := range item.headers {
				for _, v := range values {
					w.Header().Add(k, v)
				}
			}
			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(item.status)
			w.Write(item.body)
			return
		}

		recorder := &responseCaptureWriter{
			ResponseWriter: w,
			body:           &bytes.Buffer{},
			status:         http.StatusOK,
		}
		w.Header().Set("X-Cache", "MISS")
		next.ServeHTTP(recorder, r)

		if recorder.status >= 200 && recorder.status < 300 && !strings.Contains(recorder.Header().Get("Cache-Control"), "no-store") {
			cs.Set(key, recorder.status, w.Header().Clone(), recorder.body.Bytes())
		}
	})
}
