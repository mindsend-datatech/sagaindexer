package domain

import (
	"testing"
	"time"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

func TestCheckpointFrequency_IsConfiguredTo12Blocks(t *testing.T) {
	assert.Equal(t, 12, CheckpointFrequency)
}

func TestCheckpoint_FieldsAreAccessible(t *testing.T) {
	now := time.Now()
	cp := Checkpoint{
		PoolAddress: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		BlockNumber: 18000000,
		UpdatedAt:   now,
	}

	assert.Equal(t, common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"), cp.PoolAddress)
	assert.Equal(t, uint64(18000000), cp.BlockNumber)
	assert.Equal(t, now, cp.UpdatedAt)
}

func TestShouldCheckpoint_ReturnsTrueAfter12Blocks(t *testing.T) {
	lastCheckpoint := uint64(18000000)
	currentBlock := uint64(18000012)

	assert.True(t, ShouldCheckpoint(lastCheckpoint, currentBlock))
}

func TestShouldCheckpoint_ReturnsFalseBefore12Blocks(t *testing.T) {
	lastCheckpoint := uint64(18000000)
	currentBlock := uint64(18000011)

	assert.False(t, ShouldCheckpoint(lastCheckpoint, currentBlock))
}

func TestShouldCheckpoint_ReturnsTrueAfterMoreThan12Blocks(t *testing.T) {
	lastCheckpoint := uint64(18000000)
	currentBlock := uint64(18000100)

	assert.True(t, ShouldCheckpoint(lastCheckpoint, currentBlock))
}

func TestShouldCheckpoint_ReturnsFalseAtSameBlock(t *testing.T) {
	lastCheckpoint := uint64(18000000)
	currentBlock := uint64(18000000)

	assert.False(t, ShouldCheckpoint(lastCheckpoint, currentBlock))
}
