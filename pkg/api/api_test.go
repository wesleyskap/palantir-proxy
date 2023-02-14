package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

func TestAPIRoutesHandler(t *testing.T) {
	r := router.NewRouter()
	srv := NewServer(r)

	body := []byte(`{
		"id": "dynamic-1",
		"host": "dynamic.local",
		"path_prefix": "/api",
		"target_url": "http://127.0.0.1:9000"
	}`)

	req := httptest.NewRequest("POST", "/api/v1/routes", bytes.NewBuffer(body))
	w := httptest.NewRecorder()

	srv.RoutesHandler(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d", w.Code)
	}

	reqMatch := httptest.NewRequest("GET", "http://dynamic.local/api/users", nil)
	matched, err := r.Match(reqMatch)
	if err != nil || matched.ID != "dynamic-1" {
		t.Fatalf("expected route dynamic-1 to be matched after REST creation")
	}
}
