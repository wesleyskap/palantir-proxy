package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, 1*time.Second)

	if !rl.Allow("127.0.0.1") {
		t.Fatal("expected first request allowed")
	}
	if !rl.Allow("127.0.0.1") {
		t.Fatal("expected second request allowed")
	}
	if rl.Allow("127.0.0.1") {
		t.Fatal("expected third request to be rejected")
	}

	handler := rl.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest("GET", "/", nil)
	req.RemoteAddr = "192.168.1.50"
	w1 := httptest.NewRecorder()
	handler.ServeHTTP(w1, req)
	if w1.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d", w1.Code)
	}
}
