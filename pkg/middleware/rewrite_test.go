package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHeaderModifier(t *testing.T) {
	reqAdd := map[string]string{"X-Proxy-By": "Palantir"}
	respAdd := map[string]string{"X-Custom-Header": "Secured"}
	reqRemove := []string{"X-Delete-Me"}

	hm := NewHeaderModifier(reqAdd, respAdd, reqRemove)

	handler := hm.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-Proxy-By") != "Palantir" {
			t.Errorf("expected X-Proxy-By to be Palantir, got %s", r.Header.Get("X-Proxy-By"))
		}
		if r.Header.Get("X-Delete-Me") != "" {
			t.Errorf("expected X-Delete-Me to be deleted")
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/test", nil)
	req.Header.Set("X-Delete-Me", "active")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Header().Get("X-Custom-Header") != "Secured" {
		t.Errorf("expected response header X-Custom-Header to be Secured")
	}
}

func TestPathRewriter(t *testing.T) {
	pr := NewPathRewriter("/api/v1", "/internal")

	handler := pr.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/users" {
			t.Errorf("expected rewritten path /internal/users, got %s", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))

	req := httptest.NewRequest(http.MethodGet, "/api/v1/users", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
}
