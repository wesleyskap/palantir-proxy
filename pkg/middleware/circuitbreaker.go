package middleware

import (
	"errors"
	"sync"
	"time"
)

var (
	// ErrCircuitOpen is returned when the circuit breaker is in Open state.
	ErrCircuitOpen = errors.New("circuitbreaker: state is OPEN, requests rejected")
)

type CircuitState int

const (
	StateClosed CircuitState = iota
	StateOpen
	StateHalfOpen
)

// CircuitBreaker tracks failure threshold and halts traffic on backend failures.
// Struct fields ordered largest to smallest byte size for memory alignment.
type CircuitBreaker struct {
	lastStateChange time.Time
	cooldown        time.Duration
	failures        int64
	threshold       int64
	state           CircuitState
	mu              sync.Mutex
}

// NewCircuitBreaker initializes a CircuitBreaker.
func NewCircuitBreaker(failureThreshold int64, cooldownWindow time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		threshold: failureThreshold,
		cooldown:  cooldownWindow,
		state:     StateClosed,
	}
}

// Allow checks whether execution should be permitted.
func (cb *CircuitBreaker) Allow() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	if cb.state == StateOpen {
		if now.Sub(cb.lastStateChange) >= cb.cooldown {
			cb.state = StateHalfOpen
			cb.lastStateChange = now
			return nil
		}
		return ErrCircuitOpen
	}
	return nil
}

// RecordResult records success or failure to update state.
func (cb *CircuitBreaker) RecordResult(success bool) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	now := time.Now()
	if success {
		cb.failures = 0
		if cb.state == StateHalfOpen {
			cb.state = StateClosed
			cb.lastStateChange = now
		}
		return
	}

	cb.failures++
	if cb.failures >= cb.threshold {
		cb.state = StateOpen
		cb.lastStateChange = now
	}
}

// State returns current state string.
func (cb *CircuitBreaker) State() string {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return "CLOSED"
	case StateOpen:
		return "OPEN"
	case StateHalfOpen:
		return "HALF_OPEN"
	default:
		return "UNKNOWN"
	}
}
