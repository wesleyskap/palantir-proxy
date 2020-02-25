package middleware

import (
	"testing"
	"time"
)

func TestCircuitBreaker(t *testing.T) {
	cb := NewCircuitBreaker(2, 50*time.Millisecond)

	if err := cb.Allow(); err != nil {
		t.Fatalf("expected allowed, got %v", err)
	}

	cb.RecordResult(false)
	cb.RecordResult(false)

	if err := cb.Allow(); err != ErrCircuitOpen {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}

	time.Sleep(60 * time.Millisecond)

	if err := cb.Allow(); err != nil {
		t.Fatalf("expected allowed in half-open state, got %v", err)
	}
	if cb.State() != "HALF_OPEN" {
		t.Fatalf("expected state HALF_OPEN, got %s", cb.State())
	}

	cb.RecordResult(true)
	if cb.State() != "CLOSED" {
		t.Fatalf("expected state CLOSED after recovery, got %s", cb.State())
	}
}
