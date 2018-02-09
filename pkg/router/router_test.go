package router

import (
	"net/http/httptest"
	"testing"
)

func TestRouterMatching(t *testing.T) {
	r := NewRouter()
	route := &Route{
		ID:         "api-route",
		Host:       "api.example.com",
		PathPrefix: "/v1",
		Priority:   10,
	}
	r.AddRoute(route)

	req1 := httptest.NewRequest("GET", "http://api.example.com/v1/users", nil)
	matched, err := r.Match(req1)
	if err != nil {
		t.Fatalf("expected match, got error: %v", err)
	}
	if matched.ID != "api-route" {
		t.Errorf("expected route ID api-route, got %s", matched.ID)
	}

	req2 := httptest.NewRequest("GET", "http://other.com/v1/users", nil)
	_, err = r.Match(req2)
	if err == nil {
		t.Fatal("expected match failure for wrong host")
	}
}
