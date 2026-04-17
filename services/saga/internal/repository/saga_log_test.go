package repository

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSagaLogRepository_SaveAndGet(t *testing.T) {
	repo := NewMemorySagaLogRepository()

	log := &SagaLog{
		SagaID:    "saga-123",
		SagaName:  "test-saga",
		State:     "completed",
		StartedAt: time.Now(),
	}

	err := repo.Save(log)
	require.NoError(t, err)

	retrieved, err := repo.Get("saga-123")
	require.NoError(t, err)
	assert.Equal(t, "test-saga", retrieved.SagaName)
	assert.Equal(t, "completed", retrieved.State)
}

func TestSagaLogRepository_GetNotFound(t *testing.T) {
	repo := NewMemorySagaLogRepository()

	_, err := repo.Get("nonexistent")
	assert.Equal(t, ErrSagaNotFound, err)
}

func TestSagaLogRepository_UpdateState(t *testing.T) {
	repo := NewMemorySagaLogRepository()

	log := &SagaLog{
		SagaID:    "saga-123",
		SagaName:  "test-saga",
		State:     "running",
		StartedAt: time.Now(),
	}

	err := repo.Save(log)
	require.NoError(t, err)

	err = repo.UpdateState("saga-123", "completed")
	require.NoError(t, err)

	retrieved, _ := repo.Get("saga-123")
	assert.Equal(t, "completed", retrieved.State)
}

func TestSagaLogRepository_AddStepLog(t *testing.T) {
	repo := NewMemorySagaLogRepository()

	log := &SagaLog{
		SagaID:    "saga-123",
		SagaName:  "test-saga",
		State:     "running",
		StartedAt: time.Now(),
	}

	err := repo.Save(log)
	require.NoError(t, err)

	stepLog := &StepLog{
		StepName:  "step1",
		Action:    "execute",
		Success:   true,
		Timestamp: time.Now(),
	}

	err = repo.AddStepLog("saga-123", stepLog)
	require.NoError(t, err)

	retrieved, _ := repo.Get("saga-123")
	require.Len(t, retrieved.Steps, 1)
	assert.Equal(t, "step1", retrieved.Steps[0].StepName)
}

func TestSagaLogRepository_ListPending(t *testing.T) {
	repo := NewMemorySagaLogRepository()

	// Add completed saga
	_ = repo.Save(&SagaLog{
		SagaID:    "saga-1",
		SagaName:  "test",
		State:     "completed",
		StartedAt: time.Now(),
	})

	// Add pending saga
	_ = repo.Save(&SagaLog{
		SagaID:    "saga-2",
		SagaName:  "test",
		State:     "running",
		StartedAt: time.Now(),
	})

	// Add failed saga
	_ = repo.Save(&SagaLog{
		SagaID:    "saga-3",
		SagaName:  "test",
		State:     "failed",
		StartedAt: time.Now(),
	})

	pending, err := repo.ListByState("running")
	require.NoError(t, err)
	assert.Len(t, pending, 1)
	assert.Equal(t, "saga-2", pending[0].SagaID)
}
