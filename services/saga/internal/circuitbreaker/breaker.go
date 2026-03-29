package circuitbreaker

import (
	"errors"
	"sync"
	"time"

	"sagaindexer/shared/metrics" // Add this import
)

// State represents the circuit breaker state.
type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

func (s State) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

// ErrCircuitOpen is returned when the circuit is open.
var ErrCircuitOpen = errors.New("circuit breaker is open")

// Config holds circuit breaker configuration.
type Config struct {
	FailureThreshold   int
	ResetTimeout       time.Duration
	HalfOpenMaxRequest int
}

// Stats holds circuit breaker statistics.
type Stats struct {
	Name          string
	State         State
	TotalSuccess  uint64
	TotalFailure  uint64
	ConsecFailure int
}

// CircuitBreaker implements the circuit breaker pattern.
type CircuitBreaker struct {
	name   string
	config Config

	mu            sync.RWMutex
	state         State
	failureCount  int
	successCount  uint64
	totalFailure  uint64
	lastFailure   time.Time
	halfOpenCount int
}

// New creates a new circuit breaker.
func New(name string, config Config) *CircuitBreaker {
	if config.FailureThreshold <= 0 {
		config.FailureThreshold = 5
	}
	if config.ResetTimeout <= 0 {
		config.ResetTimeout = 30 * time.Second
	}
	if config.HalfOpenMaxRequest <= 0 {
		config.HalfOpenMaxRequest = 1
	}

	cb := &CircuitBreaker{
		name:   name,
		config: config,
		state:  StateClosed,
	}
	metrics.SetCircuitBreakerState(cb.name, int(cb.state)) // Record initial state
	return cb
}

// State returns the current circuit state.
func (cb *CircuitBreaker) State() State {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return cb.currentState()
}

// currentState returns the current state, handling timeout transitions.
// Must be called with at least a read lock held.
func (cb *CircuitBreaker) currentState() State {
	if cb.state == StateOpen {
		if time.Since(cb.lastFailure) >= cb.config.ResetTimeout {
			cb.state = StateHalfOpen // Transition to HalfOpen
			metrics.SetCircuitBreakerState(cb.name, int(cb.state))
		}
	}
	return cb.state
}

// AllowRequest returns true if a request should be allowed.
func (cb *CircuitBreaker) AllowRequest() bool {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	state := cb.currentState()

	switch state {
	case StateClosed:
		return true
	case StateOpen:
		return false
	case StateHalfOpen:
		if cb.halfOpenCount < cb.config.HalfOpenMaxRequest {
			cb.halfOpenCount++
			return true
		}
		return false
	default:
		return false
	}
}

// RecordSuccess records a successful operation.
func (cb *CircuitBreaker) RecordSuccess() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.successCount++
	cb.failureCount = 0

	state := cb.currentState()
	if state == StateHalfOpen {
		cb.state = StateClosed
		metrics.SetCircuitBreakerState(cb.name, int(cb.state)) // Transition to Closed
		cb.halfOpenCount = 0
	}
}

// RecordFailure records a failed operation.
func (cb *CircuitBreaker) RecordFailure() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.failureCount++
	cb.totalFailure++
	cb.lastFailure = time.Now()

	state := cb.currentState()

	if state == StateHalfOpen {
		cb.state = StateOpen
		metrics.SetCircuitBreakerState(cb.name, int(cb.state)) // Transition to Open
		cb.halfOpenCount = 0
		return
	}

	if cb.failureCount >= cb.config.FailureThreshold {
		cb.state = StateOpen
		metrics.SetCircuitBreakerState(cb.name, int(cb.state)) // Transition to Open
	}
}

// Execute runs the given function with circuit breaker protection.
func (cb *CircuitBreaker) Execute(fn func() (interface{}, error)) (interface{}, error) {
	if !cb.AllowRequest() {
		return nil, ErrCircuitOpen
	}

	result, err := fn()

	if err != nil {
		cb.RecordFailure()
		return nil, err
	}

	cb.RecordSuccess()
	return result, nil
}

// Stats returns circuit breaker statistics.
func (cb *CircuitBreaker) Stats() Stats {
	cb.mu.RLock()
	defer cb.mu.RUnlock()

	return Stats{
		Name:          cb.name,
		State:         cb.currentState(),
		TotalSuccess:  cb.successCount,
		TotalFailure:  cb.totalFailure,
		ConsecFailure: cb.failureCount,
	}
}

// Reset resets the circuit breaker to closed state.
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	cb.state = StateClosed
	cb.failureCount = 0
	cb.halfOpenCount = 0
}
