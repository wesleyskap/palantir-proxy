package logging

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestStructuredLogger(t *testing.T) {
	buf := new(bytes.Buffer)
	logger := NewLogger(buf)

	entry := LogEntry{
		Timestamp:  time.Now(),
		Level:      "INFO",
		Message:    "Request proxied",
		Host:       "api.example.com",
		Path:       "/v1/users",
		ClientIP:   "192.168.1.1",
		StatusCode: 200,
		DurationMs: 12,
	}

	if err := logger.LogRequest(entry); err != nil {
		t.Fatalf("LogRequest failed: %v", err)
	}

	out := strings.TrimSpace(buf.String())
	var decoded LogEntry
	if err := json.Unmarshal([]byte(out), &decoded); err != nil {
		t.Fatalf("failed to decode log json: %v", err)
	}

	if decoded.Host != "api.example.com" {
		t.Errorf("expected host api.example.com, got %s", decoded.Host)
	}
}
