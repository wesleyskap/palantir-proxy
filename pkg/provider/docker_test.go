package provider

import (
	"testing"
)

func TestParseLabels(t *testing.T) {
	labels := map[string]string{
		"palantir.enable":                  "true",
		"palantir.http.routers.name":        "user-service",
		"palantir.http.routers.host":        "users.local",
		"palantir.http.routers.path_prefix": "/users",
		"palantir.http.services.port":       "3000",
	}

	routes, err := ParseLabels(labels)
	if err != nil || len(routes) != 1 {
		t.Fatalf("expected 1 route parsed, got %d, err: %v", len(routes), err)
	}

	r := routes[0]
	if r.Host != "users.local" || r.PathPrefix != "/users" {
		t.Errorf("unexpected route config: %+v", r)
	}
}
