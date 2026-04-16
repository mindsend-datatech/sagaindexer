package repository

import (
	"database/sql"
	"fmt"
	"math/big"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
)

// EventRepository handles persistence of blockchain events.
type EventRepository struct {
	db *DB
}

// NewEventRepository creates a new event repository.
func NewEventRepository(db *DB) *EventRepository {
	return &EventRepository{db: db}
}

// InsertSwap persists a swap event. Returns error if duplicate (tx_hash, log_index).
func (r *EventRepository) InsertSwap(event *domain.SwapEvent) error {
	_, err := r.db.Exec(`
		INSERT INTO swap_events (
			pool_address, block_number, tx_hash, log_index,
			sender, recipient, amount0, amount1,
			sqrt_price_x96, liquidity, tick
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.PoolAddress.Hex(),
		event.BlockNumber,
		event.TxHash.Hex(),
		event.LogIndex,
		event.Sender.Hex(),
		event.Recipient.Hex(),
		event.Amount0.String(),
		event.Amount1.String(),
		event.SqrtPriceX96.String(),
		event.Liquidity.String(),
		event.Tick,
	)
	return err
}

// InsertMint persists a mint event. Returns error if duplicate (tx_hash, log_index).
func (r *EventRepository) InsertMint(event *domain.MintEvent) error {
	_, err := r.db.Exec(`
		INSERT INTO mint_events (
			pool_address, block_number, tx_hash, log_index,
			sender, owner, tick_lower, tick_upper,
			amount, amount0, amount1
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.PoolAddress.Hex(),
		event.BlockNumber,
		event.TxHash.Hex(),
		event.LogIndex,
		event.Sender.Hex(),
		event.Owner.Hex(),
		event.TickLower,
		event.TickUpper,
		event.Amount.String(),
		event.Amount0.String(),
		event.Amount1.String(),
	)
	return err
}

// GetSwapsByPool retrieves swap events for a pool within a block range.
func (r *EventRepository) GetSwapsByPool(pool common.Address, fromBlock, toBlock uint64) ([]domain.SwapEvent, error) {
	rows, err := r.db.Query(`
		SELECT pool_address, block_number, tx_hash, log_index,
			sender, recipient, amount0, amount1,
			sqrt_price_x96, liquidity, tick
		FROM swap_events
		WHERE pool_address = ? AND block_number >= ? AND block_number <= ?
		ORDER BY block_number, log_index`,
		pool.Hex(), fromBlock, toBlock,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanSwapRows(rows)
}

// GetMintsByPool retrieves mint events for a pool within a block range.
func (r *EventRepository) GetMintsByPool(pool common.Address, fromBlock, toBlock uint64) ([]domain.MintEvent, error) {
	rows, err := r.db.Query(`
		SELECT pool_address, block_number, tx_hash, log_index,
			sender, owner, tick_lower, tick_upper,
			amount, amount0, amount1
		FROM mint_events
		WHERE pool_address = ? AND block_number >= ? AND block_number <= ?
		ORDER BY block_number, log_index`,
		pool.Hex(), fromBlock, toBlock,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanMintRows(rows)
}

// CountSwapsByPool returns the number of swap events for a pool.
func (r *EventRepository) CountSwapsByPool(pool common.Address) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM swap_events WHERE pool_address = ?",
		pool.Hex(),
	).Scan(&count)
	return count, err
}

// CountMintsByPool returns the number of mint events for a pool.
func (r *EventRepository) CountMintsByPool(pool common.Address) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM mint_events WHERE pool_address = ?",
		pool.Hex(),
	).Scan(&count)
	return count, err
}

// InsertBurn persists a burn event. Returns error if duplicate (tx_hash, log_index).
func (r *EventRepository) InsertBurn(event *domain.BurnEvent) error {
	_, err := r.db.Exec(`
		INSERT INTO burn_events (
			pool_address, block_number, tx_hash, log_index,
			owner, tick_lower, tick_upper,
			amount, amount0, amount1
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		event.PoolAddress.Hex(),
		event.BlockNumber,
		event.TxHash.Hex(),
		event.LogIndex,
		event.Owner.Hex(),
		event.TickLower,
		event.TickUpper,
		event.Amount.String(),
		event.Amount0.String(),
		event.Amount1.String(),
	)
	return err
}

// GetBurnsByPool retrieves burn events for a pool within a block range.
func (r *EventRepository) GetBurnsByPool(pool common.Address, fromBlock, toBlock uint64) ([]domain.BurnEvent, error) {
	rows, err := r.db.Query(`
		SELECT pool_address, block_number, tx_hash, log_index,
			owner, tick_lower, tick_upper,
			amount, amount0, amount1
		FROM burn_events
		WHERE pool_address = ? AND block_number >= ? AND block_number <= ?
		ORDER BY block_number, log_index`,
		pool.Hex(), fromBlock, toBlock,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanBurnRows(rows)
}

// CountBurnsByPool returns the number of burn events for a pool.
func (r *EventRepository) CountBurnsByPool(pool common.Address) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM burn_events WHERE pool_address = ?",
		pool.Hex(),
	).Scan(&count)
	return count, err
}

// IsEventProcessed checks if a log with the given txHash and logIndex has already been persisted.
func (r *EventRepository) IsEventProcessed(txHash common.Hash, logIndex uint) (bool, error) {
	var exists bool
	query := `
		SELECT EXISTS (
			SELECT 1 FROM swap_events WHERE tx_hash = ? AND log_index = ?
			UNION ALL
			SELECT 1 FROM mint_events WHERE tx_hash = ? AND log_index = ?
			UNION ALL
			SELECT 1 FROM burn_events WHERE tx_hash = ? AND log_index = ?
		)`
	
	err := r.db.QueryRow(query, 
		txHash.Hex(), logIndex,
		txHash.Hex(), logIndex,
		txHash.Hex(), logIndex,
	).Scan(&exists)
	
	return exists, err
}

func scanSwapRows(rows *sql.Rows) ([]domain.SwapEvent, error) {
	var events []domain.SwapEvent
	for rows.Next() {
		var (
			poolAddr, txHash, sender, recipient       string
			amount0, amount1, sqrtPrice, liquidity    string
			blockNumber                               uint64
			logIndex                                  uint
			tick                                      int32
		)

		err := rows.Scan(
			&poolAddr, &blockNumber, &txHash, &logIndex,
			&sender, &recipient, &amount0, &amount1,
			&sqrtPrice, &liquidity, &tick,
		)
		if err != nil {
			return nil, fmt.Errorf("scan swap row: %w", err)
		}

		event := domain.SwapEvent{
			PoolAddress:  common.HexToAddress(poolAddr),
			BlockNumber:  blockNumber,
			TxHash:       common.HexToHash(txHash),
			LogIndex:     logIndex,
			Sender:       common.HexToAddress(sender),
			Recipient:    common.HexToAddress(recipient),
			Tick:         tick,
		}

		event.Amount0, _ = parseBigInt(amount0)
		event.Amount1, _ = parseBigInt(amount1)
		event.SqrtPriceX96, _ = parseBigInt(sqrtPrice)
		event.Liquidity, _ = parseBigInt(liquidity)

		events = append(events, event)
	}
	return events, rows.Err()
}

func scanMintRows(rows *sql.Rows) ([]domain.MintEvent, error) {
	var events []domain.MintEvent
	for rows.Next() {
		var (
			poolAddr, txHash, sender, owner    string
			amount, amount0, amount1           string
			blockNumber                        uint64
			logIndex                           uint
			tickLower, tickUpper               int32
		)

		err := rows.Scan(
			&poolAddr, &blockNumber, &txHash, &logIndex,
			&sender, &owner, &tickLower, &tickUpper,
			&amount, &amount0, &amount1,
		)
		if err != nil {
			return nil, fmt.Errorf("scan mint row: %w", err)
		}

		event := domain.MintEvent{
			PoolAddress: common.HexToAddress(poolAddr),
			BlockNumber: blockNumber,
			TxHash:      common.HexToHash(txHash),
			LogIndex:    logIndex,
			Sender:      common.HexToAddress(sender),
			Owner:       common.HexToAddress(owner),
			TickLower:   tickLower,
			TickUpper:   tickUpper,
		}

		event.Amount, _ = parseBigInt(amount)
		event.Amount0, _ = parseBigInt(amount0)
		event.Amount1, _ = parseBigInt(amount1)

		events = append(events, event)
	}
	return events, rows.Err()
}

func scanBurnRows(rows *sql.Rows) ([]domain.BurnEvent, error) {
	var events []domain.BurnEvent
	for rows.Next() {
		var (
			poolAddr, txHash, owner        string
			amount, amount0, amount1       string
			blockNumber                    uint64
			logIndex                       uint
			tickLower, tickUpper           int32
		)

		err := rows.Scan(
			&poolAddr, &blockNumber, &txHash, &logIndex,
			&owner, &tickLower, &tickUpper,
			&amount, &amount0, &amount1,
		)
		if err != nil {
			return nil, fmt.Errorf("scan burn row: %w", err)
		}

		event := domain.BurnEvent{
			PoolAddress: common.HexToAddress(poolAddr),
			BlockNumber: blockNumber,
			TxHash:      common.HexToHash(txHash),
			LogIndex:    logIndex,
			Owner:       common.HexToAddress(owner),
			TickLower:   tickLower,
			TickUpper:   tickUpper,
		}

		event.Amount, _ = parseBigInt(amount)
		event.Amount0, _ = parseBigInt(amount0)
		event.Amount1, _ = parseBigInt(amount1)

		events = append(events, event)
	}
	return events, rows.Err()
}

func parseBigInt(s string) (*big.Int, bool) {
	n := new(big.Int)
	return n.SetString(s, 10)
}
