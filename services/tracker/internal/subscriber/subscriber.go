package subscriber

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Subscriber handles blockchain event subscription and persistence.
type Subscriber struct {
	client       *EthClient
	decoder      *Decoder
	eventRepo    *repository.EventRepository
	checkpointRepo *repository.CheckpointRepository
	pools        []common.Address
}

// NewSubscriber creates a new event subscriber.
func NewSubscriber(
	client *EthClient,
	eventRepo *repository.EventRepository,
	checkpointRepo *repository.CheckpointRepository,
	pools []common.Address,
) *Subscriber {
	return &Subscriber{
		client:         client,
		decoder:        NewDecoder(),
		eventRepo:      eventRepo,
		checkpointRepo: checkpointRepo,
		pools:          pools,
	}
}

// Backfill fetches historical logs from startBlock to endBlock.
// Uses chunked requests to avoid RPC limits.
func (s *Subscriber) Backfill(ctx context.Context, startBlock, endBlock uint64) error {
	const chunkSize = uint64(2000) // Most providers support up to 2000 blocks

	for fromBlock := startBlock; fromBlock <= endBlock; fromBlock += chunkSize {
		toBlock := fromBlock + chunkSize - 1
		if toBlock > endBlock {
			toBlock = endBlock
		}

		if err := s.fetchAndProcessLogs(ctx, fromBlock, toBlock); err != nil {
			return fmt.Errorf("fetch logs %d-%d: %w", fromBlock, toBlock, err)
		}

		// Update checkpoint after each chunk
		for _, pool := range s.pools {
			cp := &domain.Checkpoint{
				PoolAddress: pool,
				BlockNumber: toBlock,
				UpdatedAt:   time.Now(),
			}
			if err := s.checkpointRepo.Save(cp); err != nil {
				return fmt.Errorf("save checkpoint: %w", err)
			}
		}
	}

	return nil
}

// fetchAndProcessLogs fetches logs for a block range and persists events.
func (s *Subscriber) fetchAndProcessLogs(ctx context.Context, fromBlock, toBlock uint64) error {
	query := BuildFilterQuery(
		s.pools,
		big.NewInt(int64(fromBlock)),
		big.NewInt(int64(toBlock)),
	)

	logs, err := s.client.FilterLogs(ctx, query)
	if err != nil {
		return fmt.Errorf("filter logs: %w", err)
	}

	for _, log := range logs {
		if err := s.processLog(log); err != nil {
			return fmt.Errorf("process log: %w", err)
		}
	}

	return nil
}

// processLog decodes and persists a single log.
func (s *Subscriber) processLog(log types.Log) error {
	if !s.decoder.CanDecode(log) {
		return nil
	}

	if IsSwapEvent(log.Topics[0]) {
		event, err := s.decoder.DecodeSwap(log)
		if err != nil {
			return fmt.Errorf("decode swap: %w", err)
		}
		if err := s.eventRepo.InsertSwap(event); err != nil {
			// Ignore duplicate errors (idempotency)
			if !isDuplicateError(err) {
				return fmt.Errorf("insert swap: %w", err)
			}
		}
	} else if IsMintEvent(log.Topics[0]) {
		event, err := s.decoder.DecodeMint(log)
		if err != nil {
			return fmt.Errorf("decode mint: %w", err)
		}
		if err := s.eventRepo.InsertMint(event); err != nil {
			if !isDuplicateError(err) {
				return fmt.Errorf("insert mint: %w", err)
			}
		}
	} else if IsBurnEvent(log.Topics[0]) {
		event, err := s.decoder.DecodeBurn(log)
		if err != nil {
			return fmt.Errorf("decode burn: %w", err)
		}
		if err := s.eventRepo.InsertBurn(event); err != nil {
			if !isDuplicateError(err) {
				return fmt.Errorf("insert burn: %w", err)
			}
		}
	}

	return nil
}

// GetStartBlock determines where to start indexing based on checkpoints.
func (s *Subscriber) GetStartBlock(ctx context.Context, configuredStart uint64) (uint64, error) {
	// Find the lowest checkpoint among all pools
	var lowestBlock uint64 = 0
	foundAny := false

	for _, pool := range s.pools {
		cp, err := s.checkpointRepo.Get(pool)
		if err == repository.ErrCheckpointNotFound {
			continue
		}
		if err != nil {
			return 0, fmt.Errorf("get checkpoint: %w", err)
		}

		if !foundAny || cp.BlockNumber < lowestBlock {
			lowestBlock = cp.BlockNumber
			foundAny = true
		}
	}

	if foundAny {
		// Resume from checkpoint + 1
		return lowestBlock + 1, nil
	}

	// No checkpoints - use configured start block
	if configuredStart > 0 {
		return configuredStart, nil
	}

	// Default to current block
	return s.client.BlockNumber(ctx)
}

// isDuplicateError checks if an error is a SQLite UNIQUE constraint violation.
func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	// SQLite returns "UNIQUE constraint failed" for duplicate inserts
	return contains(err.Error(), "UNIQUE constraint failed")
}

func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsAt(s, substr, 0))
}

func containsAt(s, substr string, start int) bool {
	for i := start; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
