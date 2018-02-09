package router

import (
	"errors"
	"net/http"
	"strings"
	"sync"
)

var (
	// ErrNoMatchingRoute is returned when no route matches the request.
	ErrNoMatchingRoute = errors.New("router: no route matched the incoming request")
)

// Route defines matching rules and associated upstream target endpoints.
// Struct fields are ordered largest to smallest byte size for cache locality.
type Route struct {
	Targets    []*Target
	ID         string
	Host       string
	PathPrefix string
	Priority   int64
}

// Router maintains the set of active routes and matches incoming requests.
type Router struct {
	routes []*Route
	mu     sync.RWMutex
}

// NewRouter initializes an empty thread-safe request router.
func NewRouter() *Router {
	return &Router{
		routes: make([]*Route, 0),
	}
}

// AddRoute registers a new route definition into the router table.
func (r *Router) AddRoute(route *Route) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.routes = append(r.routes, route)
}

// Match inspects an incoming HTTP request and returns the matching Route.
func (r *Router) Match(req *http.Request) (*Route, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	for _, route := range r.routes {
		if r.matchHost(route, req) && r.matchPrefix(route, req) {
			return route, nil
		}
	}
	return nil, ErrNoMatchingRoute
}

func (r *Router) matchHost(route *Route, req *http.Request) bool {
	if route.Host == "" {
		return true
	}
	return strings.EqualFold(route.Host, req.Host)
}

func (r *Router) matchPrefix(route *Route, req *http.Request) bool {
	if route.PathPrefix == "" {
		return true
	}
	return strings.HasPrefix(req.URL.Path, route.PathPrefix)
}
