package main

import (
	"context"
	"testing"
	"time"

	"sagaindexer/services/saga/internal/circuitbreaker"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCreateBlockProcessingSaga(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	saga := createBlockProcessingSaga(cb)

	assert.Equal(t, "block-processing", saga.Name())
}

func TestBlockProcessingSaga_Execute(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	saga := createBlockProcessingSaga(cb)

	err := saga.Execute(context.Background())
	require.NoError(t, err)

	assert.Equal(t, "completed", saga.State().String())
}

func TestBlockProcessingSaga_GetLog(t *testing.T) {
	cb := circuitbreaker.New("test", circuitbreaker.Config{
		FailureThreshold: 3,
		ResetTimeout:     time.Second,
	})

	saga := createBlockProcessingSaga(cb)
	saga.Execute(context.Background())

	logs := saga.GetLog()

	// Should have 5 successful steps
	assert.Len(t, logs, 5)
	for _, log := range logs {
		assert.True(t, log.Success)
	}
}
