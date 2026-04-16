package repository

import (
	"database/sql"
	"fmt"
)

// BlockRepository handles persistence of block metadata.
type BlockRepository struct {
	db *DB
}

// NewBlockRepository creates a new block repository.
func NewBlockRepository(db *DB) *BlockRepository {
	return &BlockRepository{db: db}
}

// GetTimestamp retrieves the timestamp for a given block number.
// Returns 0 if not found.
func (r *BlockRepository) GetTimestamp(number uint64) (uint64, error) {
	var ts uint64
	err := r.db.QueryRow("SELECT timestamp FROM blocks WHERE number = ?", number).Scan(&ts)
	if err == sql.ErrNoRows {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("get block timestamp: %w", err)
	}
	return ts, nil
}

// Insert persists a block number and its timestamp.
func (r *BlockRepository) Insert(number, timestamp uint64) error {
	_, err := r.db.Exec("INSERT OR IGNORE INTO blocks (number, timestamp) VALUES (?, ?)", number, timestamp)
	if err != nil {
		return fmt.Errorf("insert block: %w", err)
	}
	return nil
}
