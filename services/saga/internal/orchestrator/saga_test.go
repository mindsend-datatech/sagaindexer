package orchestrator

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSaga_Execute_AllStepsSucceed(t *testing.T) {
	var executionOrder []string

	saga := New("test-saga")
	saga.AddStep(Step{
		Name: "step1",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute1")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate1")
			return nil
		},
	})
	saga.AddStep(Step{
		Name: "step2",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute2")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate2")
			return nil
		},
	})

	err := saga.Execute(context.Background())

	require.NoError(t, err)
	assert.Equal(t, []string{"execute1", "execute2"}, executionOrder)
	assert.Equal(t, StateCompleted, saga.State())
}

func TestSaga_Execute_SecondStepFails_Compensates(t *testing.T) {
	var executionOrder []string

	saga := New("test-saga")
	saga.AddStep(Step{
		Name: "step1",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute1")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate1")
			return nil
		},
	})
	saga.AddStep(Step{
		Name: "step2",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute2")
			return errors.New("step2 failed")
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate2")
			return nil
		},
	})

	err := saga.Execute(context.Background())

	require.Error(t, err)
	// Should execute step1, step2 (fail), then compensate step1
	// Note: step2 compensation is not called because step2 failed
	assert.Equal(t, []string{"execute1", "execute2", "compensate1"}, executionOrder)
	assert.Equal(t, StateCompensated, saga.State())
}

func TestSaga_Execute_ThirdStepFails_CompensatesInOrder(t *testing.T) {
	var executionOrder []string

	saga := New("test-saga")
	saga.AddStep(Step{
		Name: "step1",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute1")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate1")
			return nil
		},
	})
	saga.AddStep(Step{
		Name: "step2",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute2")
			return nil
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate2")
			return nil
		},
	})
	saga.AddStep(Step{
		Name: "step3",
		Execute: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "execute3")
			return errors.New("step3 failed")
		},
		Compensate: func(ctx context.Context) error {
			executionOrder = append(executionOrder, "compensate3")
			return nil
		},
	})

	err := saga.Execute(context.Background())

	require.Error(t, err)
	// Compensations should be in reverse order
	assert.Equal(t, []string{
		"execute1", "execute2", "execute3",
		"compensate2", "compensate1",
	}, executionOrder)
}

func TestSaga_Execute_ContextCancelled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	saga := New("test-saga")
	saga.AddStep(Step{
		Name: "step1",
		Execute: func(ctx context.Context) error {
			return nil
		},
	})

	err := saga.Execute(ctx)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "context canceled")
}

func TestSaga_Execute_WithRetry(t *testing.T) {
	attempts := 0

	saga := New("test-saga")
	saga.AddStep(Step{
		Name:       "step1",
		MaxRetries: 3,
		Execute: func(ctx context.Context) error {
			attempts++
			if attempts < 3 {
				return errors.New("temporary error")
			}
			return nil
		},
	})

	err := saga.Execute(context.Background())

	require.NoError(t, err)
	assert.Equal(t, 3, attempts)
}

func TestSaga_Execute_RetryExhausted(t *testing.T) {
	attempts := 0

	saga := New("test-saga")
	saga.AddStep(Step{
		Name:       "step1",
		MaxRetries: 2,
		Execute: func(ctx context.Context) error {
			attempts++
			return errors.New("permanent error")
		},
	})

	err := saga.Execute(context.Background())

	require.Error(t, err)
	assert.Equal(t, 2, attempts)
}

func TestSaga_GetLog(t *testing.T) {
	saga := New("test-saga")
	saga.AddStep(Step{
		Name: "step1",
		Execute: func(ctx context.Context) error {
			return nil
		},
		Compensate: func(ctx context.Context) error {
			return nil
		},
	})
	saga.AddStep(Step{
		Name: "step2",
		Execute: func(ctx context.Context) error {
			return errors.New("failed")
		},
		Compensate: func(ctx context.Context) error {
			return nil
		},
	})

	_ = saga.Execute(context.Background())

	logs := saga.GetLog()
	require.Len(t, logs, 3) // step1 execute, step2 execute (fail), step1 compensate

	assert.Equal(t, "step1", logs[0].StepName)
	assert.Equal(t, ActionExecute, logs[0].Action)
	assert.True(t, logs[0].Success)

	assert.Equal(t, "step2", logs[1].StepName)
	assert.Equal(t, ActionExecute, logs[1].Action)
	assert.False(t, logs[1].Success)

	assert.Equal(t, "step1", logs[2].StepName)
	assert.Equal(t, ActionCompensate, logs[2].Action)
	assert.True(t, logs[2].Success)
}

func TestSaga_Timeout(t *testing.T) {
	saga := New("test-saga")
	saga.SetTimeout(50 * time.Millisecond)

	saga.AddStep(Step{
		Name: "slow-step",
		Execute: func(ctx context.Context) error {
			select {
			case <-time.After(100 * time.Millisecond):
				return nil
			case <-ctx.Done():
				return ctx.Err()
			}
		},
	})

	err := saga.Execute(context.Background())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "deadline exceeded")
}
