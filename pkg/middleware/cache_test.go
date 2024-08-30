package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCacheStoreHitMiss(t *testing.T) {
	cs := NewCacheStore(500 * time.Millisecond)

	callCount := 0
	handler := cs.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("cached payload"))
	}))

	// Request 1 (MISS)
	req1 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	rec1 := httptest.NewRecorder()
	handler.ServeHTTP(rec1, req1)

	if rec1.Header().Get("X-Cache") != "MISS" || rec1.Body.String() != "cached payload" {
		t.Fatalf("expected MISS on first request")
	}

	// Request 2 (HIT)
	req2 := httptest.NewRequest(http.MethodGet, "/api/data", nil)
	rec2 := httptest.NewRecorder()
	handler.ServeHTTP(rec2, req2)

	if rec2.Header().Get("X-Cache") != "HIT" || callCount != 1 {
		t.Fatalf("expected HIT on second request without calling backend handler")
	}
}

func TestCacheBypassMutations(t *testing.T) {
	cs := NewCacheStore(1 * time.Minute)

	callCount := 0
	handler := cs.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.WriteHeader(http.StatusCreated)
	}))

	req := httptest.NewRequest(http.MethodPost, "/api/data", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if callCount != 1 {
		t.Errorf("expected mutation request to bypass cache")
	}
}
