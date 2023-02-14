package api

import (
	"encoding/json"
	"net/http"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

// Server exposes REST management endpoints for Palantir Proxy.
// Struct fields ordered largest to smallest byte size for memory alignment.
type Server struct {
	router *router.Router
}

// NewServer constructs an API Server instance.
func NewServer(r *router.Router) *Server {
	return &Server{router: r}
}

// RoutesHandler handles GET and POST requests for dynamic routes.
func (s *Server) RoutesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	switch r.Method {
	case http.MethodGet:
		s.handleGetRoutes(w, r)
	case http.MethodPost:
		s.handlePostRoute(w, r)
	default:
		http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
	}
}

func (s *Server) handleGetRoutes(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{"status": "active"})
}

func (s *Server) handlePostRoute(w http.ResponseWriter, r *http.Request) {
	var payload struct {
		ID         string `json:"id"`
		Host       string `json:"host"`
		PathPrefix string `json:"path_prefix"`
		TargetURL  string `json:"target_url"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, `{"error":"invalid json body"}`, http.StatusBadRequest)
		return
	}

	target, err := router.NewTarget(payload.TargetURL, 1)
	if err != nil {
		http.Error(w, `{"error":"invalid target url"}`, http.StatusBadRequest)
		return
	}

	route := &router.Route{
		ID:         payload.ID,
		Host:       payload.Host,
		PathPrefix: payload.PathPrefix,
		Targets:    []*router.Target{target},
	}
	s.router.AddRoute(route)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"result": "route created"})
}
