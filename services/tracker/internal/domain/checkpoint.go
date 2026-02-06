package domain

import (
	"time"

	"github.com/ethereum/go-ethereum/common"
)

// CheckpointFrequency defines how often to persist progress (in blocks).
const CheckpointFrequency = 12

// Checkpoint tracks the last processed block for a pool.
type Checkpoint struct {
	PoolAddress common.Address
	BlockNumber uint64
	UpdatedAt   time.Time
}

// ShouldCheckpoint returns true if we've processed enough blocks since last checkpoint.
func ShouldCheckpoint(lastCheckpoint, currentBlock uint64) bool {
	return currentBlock-lastCheckpoint >= CheckpointFrequency
}
