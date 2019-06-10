package health

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/wesleylima/palantir-proxy/pkg/router"
)

func TestHealthChecker(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	target, err := router.NewTarget(ts.URL, 1)
	if err != nil {
		t.Fatalf("failed creating target: %v", err)
	}

	hc := NewHealthChecker([]*router.Target{target}, 1*time.Second, 1*time.Second)
	healthy := hc.CheckTarget(target)
	if !healthy {
		t.Fatalf("expected target to be healthy")
	}
}
