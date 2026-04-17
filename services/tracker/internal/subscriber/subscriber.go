package subscriber

import (
	"context"
	"fmt"
	"math/big"
	"runtime"
	"sync"
	"time"

	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"
	"sagaindexer/shared/metrics"

	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

// Subscriber handles blockchain event subscription and persistence.
type Subscriber struct {
	client         EthClient
	decoder        *Decoder
	eventRepo      *repository.EventRepository
	checkpointRepo *repository.CheckpointRepository
	pools          []common.Address
}

// NewSubscriber creates a new event subscriber.
func NewSubscriber(
	client EthClient,
	eventRepo *repository.EventRepository,
	checkpointRepo *repository.CheckpointRepository,
	blockRepo *repository.BlockRepository,
	pools []common.Address,
) *Subscriber {
	return &Subscriber{
		client:         client,
		decoder:        NewDecoder(client, blockRepo),
		eventRepo:      eventRepo,
		checkpointRepo: checkpointRepo,
		pools:          pools,
	}
}

// Start initiates the background synchronization process.
func (s *Subscriber) Start(ctx context.Context, configuredStart uint64) error {
	startBlock, err := s.GetStartBlock(ctx, configuredStart)
	if err != nil {
		return fmt.Errorf("determine start block: %w", err)
	}

	// 1. Initial Backfill to catch up to tip
	currentTip, err := s.client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("get current tip: %w", err)
	}

	// Safety margin: Sync up to tip - 12
	if currentTip > 12 {
		endBlock := currentTip - 12
		if startBlock <= endBlock {
			fmt.Printf("Starting initial backfill from %d to %d\n", startBlock, endBlock)
			if err := s.Backfill(ctx, startBlock, endBlock); err != nil {
				return fmt.Errorf("initial backfill: %w", err)
			}
			startBlock = endBlock + 1
		}
	}

	// 2. Real-time synchronization loop
	fmt.Printf("Entering real-time sync loop from block %d\n", startBlock)
	ticker := time.NewTicker(12 * time.Second) // Ethereum block time is ~12s
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			tip, err := s.client.BlockNumber(ctx)
			if err != nil {
				fmt.Printf("Error fetching tip: %v\n", err)
				continue
			}

			if tip <= 12 {
				continue
			}

			endBlock := tip - 12
			if startBlock <= endBlock {
				if err := s.fetchAndProcessLogs(ctx, startBlock, endBlock); err != nil {
					fmt.Printf("Error processing blocks %d-%d: %v\n", startBlock, endBlock, err)
					continue
				}

				// Update checkpoints
				for _, pool := range s.pools {
					cp := &domain.Checkpoint{
						PoolAddress: pool,
						BlockNumber: endBlock,
						UpdatedAt:   time.Now(),
					}
					if err := s.checkpointRepo.Save(cp); err != nil {
						fmt.Printf("Warning: failed to save checkpoint for %s: %v\n", pool.Hex(), err)
					}
					metrics.SetBlockIndexed(pool.Hex(), endBlock)
				}
				metrics.SetBlockIndexed("overall", endBlock)
				startBlock = endBlock + 1
			}
		}
	}
}

// Backfill fetches historical logs from startBlock to endBlock.
func (s *Subscriber) Backfill(ctx context.Context, startBlock, endBlock uint64) error {
	const chunkSize = uint64(1000) // Reduced from 2000 for better rate limit compliance

	for fromBlock := startBlock; fromBlock <= endBlock; fromBlock += chunkSize {
		toBlock := fromBlock + chunkSize - 1
		if toBlock > endBlock {
			toBlock = endBlock
		}

		if err := s.fetchAndProcessLogs(ctx, fromBlock, toBlock); err != nil {
			return fmt.Errorf("fetch logs %d-%d: %w", fromBlock, toBlock, err)
		}

		for _, pool := range s.pools {
			cp := &domain.Checkpoint{
				PoolAddress: pool,
				BlockNumber: toBlock,
				UpdatedAt:   time.Now(),
			}
			if err := s.checkpointRepo.Save(cp); err != nil {
				return fmt.Errorf("save checkpoint: %w", err)
			}
			metrics.SetBlockIndexed(pool.Hex(), toBlock)
		}
		metrics.SetBlockIndexed("overall", toBlock)

		// Throttling: Pause between batches to respect RPC rate limits
		select {
		case <-time.After(500 * time.Millisecond):
		case <-ctx.Done():
			return ctx.Err()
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

	if len(logs) == 0 {
		return nil
	}

	// Use worker pool for parallel processing
	numWorkers := runtime.NumCPU()
	if numWorkers > len(logs) {
		numWorkers = len(logs)
	}

	logCh := make(chan ethtypes.Log, len(logs))
	errCh := make(chan error, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for log := range logCh {
				if err := s.processLog(log); err != nil {
					select {
					case errCh <- err:
					default:
					}
					return
				}
			}
		}()
	}

	for _, log := range logs {
		logCh <- log
	}
	close(logCh)

	wg.Wait()
	close(errCh)

	if err, ok := <-errCh; ok {
		return err
	}

	return nil
}

// processLog decodes and persists a single log.
func (s *Subscriber) processLog(log ethtypes.Log) error {
	// Pre-check: skip if already processed to save RPC calls for timestamps
	processed, err := s.eventRepo.IsEventProcessed(log.TxHash, log.Index)
	if err != nil {
		return fmt.Errorf("check if event processed: %w", err)
	}
	if processed {
		return nil
	}

	if !s.decoder.CanDecode(log) {
		return nil
	}

	if IsSwapEvent(log.Topics[0]) {
		event, err := s.decoder.DecodeSwap(log)
		if err != nil {
			return fmt.Errorf("decode swap: %w", err)
		}
		if err := s.eventRepo.InsertSwap(event); err != nil {
			if !isDuplicateError(err) {
				return fmt.Errorf("insert swap: %w", err)
			}
		}
		metrics.RecordEvent("swap", event.PoolAddress.Hex())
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
		metrics.RecordEvent("mint", event.PoolAddress.Hex())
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
		metrics.RecordEvent("burn", event.PoolAddress.Hex())
	}

	return nil
}

// GetStartBlock determines where to start indexing based on checkpoints.
func (s *Subscriber) GetStartBlock(ctx context.Context, configuredStart uint64) (uint64, error) {
	var lowestBlock uint64 = 0
	foundAny := false

	for _, pool := range s.pools {
		cp, err := s.checkpointRepo.Get(pool)
		if err == repository.ErrCheckpointNotFound {
			start := configuredStart
			if start == 0 {
				tip, err := s.client.BlockNumber(ctx)
				if err != nil {
					return 0, fmt.Errorf("get current block for pool %s: %w", pool.Hex(), err)
				}
				start = tip
			}
			cp = &domain.Checkpoint{
				PoolAddress: pool,
				BlockNumber: start,
				UpdatedAt:   time.Now(),
			}
			if err := s.checkpointRepo.Save(cp); err != nil {
				return 0, fmt.Errorf("save initial checkpoint: %w", err)
			}
		} else if err != nil {
			return 0, fmt.Errorf("get checkpoint: %w", err)
		}

		if !foundAny || cp.BlockNumber < lowestBlock {
			lowestBlock = cp.BlockNumber
			foundAny = true
		}
		metrics.SetBlockIndexed(pool.Hex(), cp.BlockNumber)
	}

	if foundAny {
		metrics.SetBlockIndexed("overall", lowestBlock)
		return lowestBlock + 1, nil
	}

	// Should not be reachable if s.pools is not empty
	return configuredStart, nil
}

// isDuplicateError checks if an error is a SQLite UNIQUE constraint violation.
func isDuplicateError(err error) bool {
	if err == nil {
		return false
	}
	const errUnique = "UNIQUE constraint failed"
	s := err.Error()
	for i := 0; i <= len(s)-len(errUnique); i++ {
		if s[i:i+len(errUnique)] == errUnique {
			return true
		}
	}
	return false
}
