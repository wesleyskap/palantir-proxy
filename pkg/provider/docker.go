package provider

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

var (
	// ErrDockerUnavailable is returned when docker socket cannot be contacted.
	ErrDockerUnavailable = errors.New("provider: docker socket communication failed")
)

// ContainerSummary represents container JSON from Docker API.
type ContainerSummary struct {
	ID     string            `json:"Id"`
	Names  []string          `json:"Names"`
	Labels map[string]string `json:"Labels"`
}

// DockerProvider discovers microservice containers via Docker socket.
// Struct fields ordered largest to smallest byte size for memory alignment.
type DockerProvider struct {
	client     *http.Client
	socketPath string
}

// NewDockerProvider initializes a DockerProvider with local socket path.
func NewDockerProvider(socketPath string) *DockerProvider {
	if socketPath == "" {
		socketPath = "/var/run/docker.sock"
	}
	transport := &http.Transport{
		DialContext: func(ctx context.Context, proto, addr string) (net.Conn, error) {
			return net.Dial("unix", socketPath)
		},
	}
	return &DockerProvider{
		socketPath: socketPath,
		client:     &http.Client{Transport: transport},
	}
}

// ParseLabels extracts Palantir Proxy routes from container labels.
func ParseLabels(labels map[string]string) ([]*router.Route, error) {
	enabled := labels["palantir.enable"]
	if !strings.EqualFold(enabled, "true") {
		return nil, nil
	}

	host := labels["palantir.http.routers.host"]
	prefix := labels["palantir.http.routers.path_prefix"]
	port := labels["palantir.http.services.port"]
	if port == "" {
		port = "8080"
	}

	rawURL := fmt.Sprintf("http://127.0.0.1:%s", port)
	target, err := router.NewTarget(rawURL, 1)
	if err != nil {
		return nil, err
	}

	route := &router.Route{
		ID:         labels["palantir.http.routers.name"],
		Host:       host,
		PathPrefix: prefix,
		Targets:    []*router.Target{target},
	}
	return []*router.Route{route}, nil
}
