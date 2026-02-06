package circuitbreaker

import (
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCircuitBreaker_InitialStateClosed(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	assert.Equal(t, StateClosed, cb.State())
}

func TestCircuitBreaker_OpensAfterThreshold(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	// Record failures
	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	assert.Equal(t, StateOpen, cb.State())
}

func TestCircuitBreaker_StaysClosedBelowThreshold(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	cb.RecordFailure()
	cb.RecordFailure()

	assert.Equal(t, StateClosed, cb.State())
}

func TestCircuitBreaker_SuccessResetsFailureCount(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	cb.RecordFailure()
	cb.RecordFailure()
	cb.RecordSuccess()

	// After success, failure count should reset
	cb.RecordFailure()
	cb.RecordFailure()

	assert.Equal(t, StateClosed, cb.State())
}

func TestCircuitBreaker_AllowsRequestWhenClosed(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	assert.True(t, cb.AllowRequest())
}

func TestCircuitBreaker_BlocksRequestWhenOpen(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	assert.False(t, cb.AllowRequest())
}

func TestCircuitBreaker_TransitionsToHalfOpen(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     10 * time.Millisecond,
	})

	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	assert.Equal(t, StateOpen, cb.State())

	// Wait for reset timeout
	time.Sleep(15 * time.Millisecond)

	assert.Equal(t, StateHalfOpen, cb.State())
	assert.True(t, cb.AllowRequest())
}

func TestCircuitBreaker_HalfOpenToClosedOnSuccess(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold:   3,
		ResetTimeout:       10 * time.Millisecond,
		HalfOpenMaxRequest: 1,
	})

	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	time.Sleep(15 * time.Millisecond)
	assert.Equal(t, StateHalfOpen, cb.State())

	cb.RecordSuccess()

	assert.Equal(t, StateClosed, cb.State())
}

func TestCircuitBreaker_HalfOpenToOpenOnFailure(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold:   3,
		ResetTimeout:       10 * time.Millisecond,
		HalfOpenMaxRequest: 1,
	})

	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	time.Sleep(15 * time.Millisecond)
	assert.Equal(t, StateHalfOpen, cb.State())

	cb.RecordFailure()

	assert.Equal(t, StateOpen, cb.State())
}

func TestCircuitBreaker_Execute_Success(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	result, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	require.NoError(t, err)
	assert.Equal(t, "success", result)
}

func TestCircuitBreaker_Execute_Failure(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	expectedErr := errors.New("operation failed")

	_, err := cb.Execute(func() (interface{}, error) {
		return nil, expectedErr
	})

	assert.Equal(t, expectedErr, err)
}

func TestCircuitBreaker_Execute_CircuitOpen(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	for i := 0; i < 3; i++ {
		cb.RecordFailure()
	}

	_, err := cb.Execute(func() (interface{}, error) {
		return "success", nil
	})

	assert.Equal(t, ErrCircuitOpen, err)
}

func TestCircuitBreaker_Stats(t *testing.T) {
	cb := New("test", Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	cb.RecordSuccess()
	cb.RecordSuccess()
	cb.RecordFailure()

	stats := cb.Stats()

	assert.Equal(t, "test", stats.Name)
	assert.Equal(t, uint64(2), stats.TotalSuccess)
	assert.Equal(t, uint64(1), stats.TotalFailure)
}
