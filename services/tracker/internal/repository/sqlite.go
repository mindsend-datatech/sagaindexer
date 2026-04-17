package repository

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// DB wraps a SQLite connection with initialization logic.
type DB struct {
	*sql.DB
}

// Open creates a new SQLite database connection and runs migrations.
func Open(path string) (*DB, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// Enable WAL mode for better concurrent read performance
	if _, err := db.Exec("PRAGMA journal_mode=WAL"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable WAL mode: %w", err)
	}

	// Enable foreign keys
	if _, err := db.Exec("PRAGMA foreign_keys=ON"); err != nil {
		db.Close()
		return nil, fmt.Errorf("enable foreign keys: %w", err)
	}

	// Set busy timeout to avoid "database is locked" errors
	if _, err := db.Exec("PRAGMA busy_timeout=5000"); err != nil {
		db.Close()
		return nil, fmt.Errorf("set busy timeout: %w", err)
	}

	// Limit to one connection to avoid "database is locked" errors during parallel writes.
	// SQLite only supports one concurrent writer.
	db.SetMaxOpenConns(1)

	wrapped := &DB{DB: db}
	if err := wrapped.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("migrate: %w", err)
	}

	return wrapped, nil
}

// migrate creates the required tables if they don't exist.
func (db *DB) migrate() error {
	schema := `
	CREATE TABLE IF NOT EXISTS swap_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pool_address TEXT NOT NULL,
		block_number INTEGER NOT NULL,
		tx_hash TEXT NOT NULL,
		log_index INTEGER NOT NULL,
		sender TEXT NOT NULL,
		recipient TEXT NOT NULL,
		amount0 TEXT NOT NULL,
		amount1 TEXT NOT NULL,
		sqrt_price_x96 TEXT NOT NULL,
		liquidity TEXT NOT NULL,
		tick INTEGER NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(tx_hash, log_index)
	);

	CREATE TABLE IF NOT EXISTS mint_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pool_address TEXT NOT NULL,
		block_number INTEGER NOT NULL,
		tx_hash TEXT NOT NULL,
		log_index INTEGER NOT NULL,
		sender TEXT NOT NULL,
		owner TEXT NOT NULL,
		tick_lower INTEGER NOT NULL,
		tick_upper INTEGER NOT NULL,
		amount TEXT NOT NULL,
		amount0 TEXT NOT NULL,
		amount1 TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(tx_hash, log_index)
	);

	CREATE TABLE IF NOT EXISTS burn_events (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		pool_address TEXT NOT NULL,
		block_number INTEGER NOT NULL,
		tx_hash TEXT NOT NULL,
		log_index INTEGER NOT NULL,
		owner TEXT NOT NULL,
		tick_lower INTEGER NOT NULL,
		tick_upper INTEGER NOT NULL,
		amount TEXT NOT NULL,
		amount0 TEXT NOT NULL,
		amount1 TEXT NOT NULL,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(tx_hash, log_index)
	);

	CREATE TABLE IF NOT EXISTS checkpoints (
		pool_address TEXT PRIMARY KEY,
		block_number INTEGER NOT NULL,
		updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS blocks (
		number INTEGER PRIMARY KEY,
		timestamp INTEGER NOT NULL
	);

	CREATE INDEX IF NOT EXISTS idx_swap_pool_block ON swap_events(pool_address, block_number);
	CREATE INDEX IF NOT EXISTS idx_mint_pool_block ON mint_events(pool_address, block_number);
	CREATE INDEX IF NOT EXISTS idx_burn_pool_block ON burn_events(pool_address, block_number);
	`

	_, err := db.Exec(schema)
	return err
}
