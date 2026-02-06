package repository

import (
	"database/sql"
	"errors"
	"time"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// ErrCheckpointNotFound is returned when no checkpoint exists for a pool.
var ErrCheckpointNotFound = errors.New("checkpoint not found")

// CheckpointRepository handles persistence of indexing progress.
type CheckpointRepository struct {
	db *DB
}

// NewCheckpointRepository creates a new checkpoint repository.
func NewCheckpointRepository(db *DB) *CheckpointRepository {
	return &CheckpointRepository{db: db}
}

// Get retrieves the checkpoint for a pool.
// Returns ErrCheckpointNotFound if no checkpoint exists.
func (r *CheckpointRepository) Get(pool common.Address) (*domain.Checkpoint, error) {
	var blockNumber uint64
	var updatedAt time.Time

	err := r.db.QueryRow(
		"SELECT block_number, updated_at FROM checkpoints WHERE pool_address = ?",
		pool.Hex(),
	).Scan(&blockNumber, &updatedAt)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrCheckpointNotFound
	}
	if err != nil {
		return nil, err
	}

	return &domain.Checkpoint{
		PoolAddress: pool,
		BlockNumber: blockNumber,
		UpdatedAt:   updatedAt,
	}, nil
}

// Save creates or updates the checkpoint for a pool.
func (r *CheckpointRepository) Save(cp *domain.Checkpoint) error {
	_, err := r.db.Exec(`
		INSERT INTO checkpoints (pool_address, block_number, updated_at)
		VALUES (?, ?, ?)
		ON CONFLICT(pool_address) DO UPDATE SET
			block_number = excluded.block_number,
			updated_at = excluded.updated_at`,
		cp.PoolAddress.Hex(),
		cp.BlockNumber,
		cp.UpdatedAt,
	)
	return err
}

// GetAll retrieves checkpoints for all pools.
func (r *CheckpointRepository) GetAll() ([]domain.Checkpoint, error) {
	rows, err := r.db.Query(
		"SELECT pool_address, block_number, updated_at FROM checkpoints ORDER BY pool_address",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var checkpoints []domain.Checkpoint
	for rows.Next() {
		var poolAddr string
		var blockNumber uint64
		var updatedAt time.Time

		if err := rows.Scan(&poolAddr, &blockNumber, &updatedAt); err != nil {
			return nil, err
		}

		checkpoints = append(checkpoints, domain.Checkpoint{
			PoolAddress: common.HexToAddress(poolAddr),
			BlockNumber: blockNumber,
			UpdatedAt:   updatedAt,
		})
	}

	return checkpoints, rows.Err()
}
