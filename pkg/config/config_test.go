package config

import (
	"io/ioutil"
	"os"
	"testing"
)

func TestLoadConfigFile(t *testing.T) {
	content := `{
		"port": 8080,
		"routes": [
			{
				"id": "web",
				"host": "example.com",
				"path_prefix": "/",
				"priority": 1,
				"targets": [{"url": "http://127.0.0.1:8081", "weight": 1}]
			}
		]
	}`
	tmpfile, err := ioutil.TempFile("", "config*.json")
	if err != nil {
		t.Fatalf("failed temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatalf("failed write: %v", err)
	}
	tmpfile.Close()

	cfg, err := LoadConfigFile(tmpfile.Name())
	if err != nil {
		t.Fatalf("load config failed: %v", err)
	}

	if cfg.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Port)
	}

	routes, err := cfg.ToRoutes()
	if err != nil || len(routes) != 1 {
		t.Fatalf("expected 1 route, got %d, err: %v", len(routes), err)
	}
}
