package repository

import (
	"errors"
	"sync"
	"time"
)

// ErrSagaNotFound is returned when a saga is not found.
var ErrSagaNotFound = errors.New("saga not found")

// StepLog records a step execution.
type StepLog struct {
	StepName  string
	Action    string // "execute" or "compensate"
	Success   bool
	Error     string
	Timestamp time.Time
	Duration  time.Duration
}

// SagaLog records a saga execution.
type SagaLog struct {
	SagaID      string
	SagaName    string
	State       string
	StartedAt   time.Time
	CompletedAt *time.Time
	Steps       []StepLog
	Error       string
}

// SagaLogRepository defines the interface for saga log persistence.
type SagaLogRepository interface {
	Save(log *SagaLog) error
	Get(sagaID string) (*SagaLog, error)
	UpdateState(sagaID, state string) error
	AddStepLog(sagaID string, step *StepLog) error
	ListByState(state string) ([]SagaLog, error)
}

// MemorySagaLogRepository is an in-memory implementation.
type MemorySagaLogRepository struct {
	mu   sync.RWMutex
	logs map[string]*SagaLog
}

// NewMemorySagaLogRepository creates a new in-memory saga log repository.
func NewMemorySagaLogRepository() *MemorySagaLogRepository {
	return &MemorySagaLogRepository{
		logs: make(map[string]*SagaLog),
	}
}

// Save saves a saga log.
func (r *MemorySagaLogRepository) Save(log *SagaLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.logs[log.SagaID] = log
	return nil
}

// Get retrieves a saga log by ID.
func (r *MemorySagaLogRepository) Get(sagaID string) (*SagaLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	log, ok := r.logs[sagaID]
	if !ok {
		return nil, ErrSagaNotFound
	}
	return log, nil
}

// UpdateState updates the state of a saga.
func (r *MemorySagaLogRepository) UpdateState(sagaID, state string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	log, ok := r.logs[sagaID]
	if !ok {
		return ErrSagaNotFound
	}

	log.State = state
	if state == "completed" || state == "failed" || state == "compensated" {
		now := time.Now()
		log.CompletedAt = &now
	}

	return nil
}

// AddStepLog adds a step log to a saga.
func (r *MemorySagaLogRepository) AddStepLog(sagaID string, step *StepLog) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	log, ok := r.logs[sagaID]
	if !ok {
		return ErrSagaNotFound
	}

	log.Steps = append(log.Steps, *step)
	return nil
}

// ListByState returns all sagas in a given state.
func (r *MemorySagaLogRepository) ListByState(state string) ([]SagaLog, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var result []SagaLog
	for _, log := range r.logs {
		if log.State == state {
			result = append(result, *log)
		}
	}
	return result, nil
}
