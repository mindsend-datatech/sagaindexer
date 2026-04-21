package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"sagaindexer/shared/metrics" // Add this import
)

// State represents the saga execution state.
type State int

const (
	StatePending State = iota
	StateRunning
	StateCompleted
	StateFailed
	StateCompensating
	StateCompensated
)

func (s State) String() string {
	switch s {
	case StatePending:
		return "pending"
	case StateRunning:
		return "running"
	case StateCompleted:
		return "completed"
	case StateFailed:
		return "failed"
	case StateCompensating:
		return "compensating"
	case StateCompensated:
		return "compensated"
	default:
		return "unknown"
	}
}

// Action represents a saga log action type.
type Action int

const (
	ActionExecute Action = iota
	ActionCompensate
)

// LogEntry records a saga step execution.
type LogEntry struct {
	StepName  string
	Action    Action
	Success   bool
	Error     string
	Timestamp time.Time
	Duration  time.Duration
}

// Step represents a saga step with execute and compensate actions.
type Step struct {
	Name       string
	Execute    func(ctx context.Context) error
	Compensate func(ctx context.Context) error
	MaxRetries int
	RetryDelay time.Duration
}

// Saga orchestrates a distributed transaction.
type Saga struct {
	name    string
	steps   []Step
	state   State
	timeout time.Duration
	log     []LogEntry

	mu sync.RWMutex
}

// New creates a new saga.
func New(name string) *Saga {
	return &Saga{
		name:    name,
		steps:   make([]Step, 0),
		state:   StatePending,
		timeout: 5 * time.Minute,
		log:     make([]LogEntry, 0),
	}
}

// AddStep adds a step to the saga.
func (s *Saga) AddStep(step Step) {
	if step.MaxRetries <= 0 {
		step.MaxRetries = 1
	}
	if step.RetryDelay <= 0 {
		step.RetryDelay = 100 * time.Millisecond
	}
	s.steps = append(s.steps, step)
}

// SetTimeout sets the overall saga timeout.
func (s *Saga) SetTimeout(timeout time.Duration) {
	s.timeout = timeout
}

// State returns the current saga state.
func (s *Saga) State() State {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.state
}

// Execute runs the saga.
func (s *Saga) Execute(ctx context.Context) error {
	s.mu.Lock()
	s.state = StateRunning
	metrics.RecordSagaExecution(s.name, s.state.String()) // Record saga started
	s.mu.Unlock()

	// Apply timeout
	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	var completedSteps []int

	for i, step := range s.steps {
		select {
		case <-ctx.Done():
			s.compensate(ctx, completedSteps)
			metrics.RecordSagaExecution(s.name, StateFailed.String()) // Record saga failed due to context
			return ctx.Err()
		default:
		}

		err := s.executeStep(ctx, step)
		if err != nil {
			s.compensate(ctx, completedSteps)
			metrics.RecordSagaExecution(s.name, StateFailed.String()) // Record saga failed
			return fmt.Errorf("step %s failed: %w", step.Name, err)
		}

		completedSteps = append(completedSteps, i)
	}

	s.mu.Lock()
	s.state = StateCompleted
	metrics.RecordSagaExecution(s.name, s.state.String()) // Record saga completed
	s.mu.Unlock()

	return nil
}

// executeStep executes a single step with retry logic.
func (s *Saga) executeStep(ctx context.Context, step Step) error {
	var lastErr error
	start := time.Now()

	for attempt := 0; attempt < step.MaxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(step.RetryDelay):
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		err := step.Execute(ctx)
		duration := time.Since(start)
		metrics.RecordSagaStepDuration(s.name, step.Name, "execute", err == nil, duration)

		if err == nil {
			s.addLogEntry(step.Name, ActionExecute, true, "", duration)
			return nil
		}

		lastErr = err
	}

	s.addLogEntry(step.Name, ActionExecute, false, lastErr.Error(), time.Since(start))
	return lastErr
}

// compensate runs compensating actions in reverse order.
func (s *Saga) compensate(ctx context.Context, completedSteps []int) {
	s.mu.Lock()
	s.state = StateCompensating
	metrics.RecordSagaExecution(s.name, s.state.String()) // Record saga compensating
	s.mu.Unlock()

	// Compensate in reverse order
	for i := len(completedSteps) - 1; i >= 0; i-- {
		stepIndex := completedSteps[i]
		step := s.steps[stepIndex]

		if step.Compensate == nil {
			continue
		}

		start := time.Now()
		err := step.Compensate(ctx)
		duration := time.Since(start)
		metrics.RecordSagaStepDuration(s.name, step.Name, "compensate", err == nil, duration)

		if err != nil {
			s.addLogEntry(step.Name, ActionCompensate, false, err.Error(), duration)
		} else {
			s.addLogEntry(step.Name, ActionCompensate, true, "", duration)
		}
	}

	s.mu.Lock()
	s.state = StateCompensated
	metrics.RecordSagaExecution(s.name, s.state.String()) // Record saga compensated
	s.mu.Unlock()
}

// addLogEntry adds an entry to the saga log.
func (s *Saga) addLogEntry(stepName string, action Action, success bool, errMsg string, duration time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.log = append(s.log, LogEntry{
		StepName:  stepName,
		Action:    action,
		Success:   success,
		Error:     errMsg,
		Timestamp: time.Now(),
		Duration:  duration,
	})
}

// GetLog returns the saga execution log.
func (s *Saga) GetLog() []LogEntry {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]LogEntry, len(s.log))
	copy(result, s.log)
	return result
}

// Name returns the saga name.
func (s *Saga) Name() string {
	return s.name
}
