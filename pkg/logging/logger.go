package logging

import (
	"encoding/json"
	"io"
	"os"
	"sync"
	"time"
)

// LogEntry represents a structured JSON access log record.
// Fields ordered largest to smallest byte size for memory alignment.
type LogEntry struct {
	Timestamp  time.Time `json:"timestamp"`
	Message    string    `json:"message"`
	Level      string    `json:"level"`
	Path       string    `json:"path"`
	Host       string    `json:"host"`
	ClientIP   string    `json:"client_ip"`
	DurationMs int64     `json:"duration_ms"`
	StatusCode int       `json:"status_code"`
}

// Logger writes structured JSON entries to an output stream.
type Logger struct {
	writer io.Writer
	mu     sync.Mutex
}

// NewLogger initializes a Logger instance writing to out.
func NewLogger(out io.Writer) *Logger {
	if out == nil {
		out = os.Stdout
	}
	return &Logger{writer: out}
}

// LogRequest emits a structured access log line.
func (l *Logger) LogRequest(entry LogEntry) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}
	data, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	_, err = l.writer.Write(append(data, '\n'))
	return err
}
