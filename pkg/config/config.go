package config

import (
	"encoding/json"
	"errors"
	"io/ioutil"

	"github.com/wesleyskap/palantir-proxy/pkg/router"
)

var (
	// ErrInvalidConfigPath is returned when configuration file path is empty.
	ErrInvalidConfigPath = errors.New("config: file path cannot be empty")
)

// TargetConfig represents serialized target endpoints.
// Fields ordered largest to smallest.
type TargetConfig struct {
	URL    string `json:"url"`
	Weight int64  `json:"weight"`
}

// RouteConfig represents serialized route rules.
// Fields ordered largest to smallest.
type RouteConfig struct {
	Targets    []TargetConfig `json:"targets"`
	ID         string         `json:"id"`
	Host       string         `json:"host"`
	PathPrefix string         `json:"path_prefix"`
	Priority   int64          `json:"priority"`
}

// FileConfig holds top-level configuration.
type FileConfig struct {
	Routes []RouteConfig `json:"routes"`
	Port   int           `json:"port"`
}

// LoadConfigFile reads and parses JSON static configuration.
func LoadConfigFile(path string) (*FileConfig, error) {
	if path == "" {
		return nil, ErrInvalidConfigPath
	}
	bytes, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg FileConfig
	if err := json.Unmarshal(bytes, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// ToRoutes converts FileConfig definitions into router.Route pointers.
func (cfg *FileConfig) ToRoutes() ([]*router.Route, error) {
	routes := make([]*router.Route, 0, len(cfg.Routes))
	for _, rc := range cfg.Routes {
		targets := make([]*router.Target, 0, len(rc.Targets))
		for _, tc := range rc.Targets {
			t, err := router.NewTarget(tc.URL, tc.Weight)
			if err != nil {
				return nil, err
			}
			targets = append(targets, t)
		}
		routes = append(routes, &router.Route{
			ID:         rc.ID,
			Host:       rc.Host,
			PathPrefix: rc.PathPrefix,
			Priority:   rc.Priority,
			Targets:    targets,
		})
	}
	return routes, nil
}
