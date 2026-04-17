package subscriber

import (
	"context"
	"fmt"
	"math/big"
	"sync"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
)

type BlockRepository interface {
	GetTimestamp(number uint64) (uint64, error)
	Insert(number, timestamp uint64) error
}

// Decoder parses raw Ethereum logs into domain events.
type Decoder struct {
	client     EthClient
	blockRepo  BlockRepository
	blockCache map[uint64]uint64
	inFlight   map[uint64]chan struct{}
	cacheMu    sync.RWMutex
}

// NewDecoder creates a new event decoder.
func NewDecoder(client EthClient, blockRepo BlockRepository) *Decoder {
	return &Decoder{
		client:     client,
		blockRepo:  blockRepo,
		blockCache: make(map[uint64]uint64),
		inFlight:   make(map[uint64]chan struct{}),
	}
}

// getBlockTimestamp returns the timestamp for a given block number, using cache and coalescing.
func (d *Decoder) getBlockTimestamp(blockNumber uint64) (uint64, error) {
	// 1. Check cache
	d.cacheMu.RLock()
	ts, ok := d.blockCache[blockNumber]
	if ok {
		d.cacheMu.RUnlock()
		return ts, nil
	}

	// 2. Check persistent repository (SQLite)
	if d.blockRepo != nil {
		ts, err := d.blockRepo.GetTimestamp(blockNumber)
		if err == nil && ts > 0 {
			d.cacheMu.RUnlock() // Release RLock before acquiring Lock
			d.cacheMu.Lock()
			d.blockCache[blockNumber] = ts // Fill RAM cache
			d.cacheMu.Unlock()
			return ts, nil
		}
	}

	// 3. Check if already in flight
	if ch, inFlight := d.inFlight[blockNumber]; inFlight {
		d.cacheMu.RUnlock()
		<-ch // Wait for the other request to finish
		d.cacheMu.RLock()
		ts = d.blockCache[blockNumber]
		d.cacheMu.RUnlock()
		return ts, nil
	}
	d.cacheMu.RUnlock()

	// 4. Not in cache/DB/flight, mark as in flight
	d.cacheMu.Lock()
	// Double check cache after lock
	if ts, ok := d.blockCache[blockNumber]; ok {
		d.cacheMu.Unlock()
		return ts, nil
	}
	ch := make(chan struct{})
	d.inFlight[blockNumber] = ch
	d.cacheMu.Unlock()

	defer func() {
		d.cacheMu.Lock()
		delete(d.inFlight, blockNumber)
		close(ch)
		d.cacheMu.Unlock()
	}()

	header, err := d.client.HeaderByNumber(context.Background(), big.NewInt(int64(blockNumber)))
	if err != nil {
		return 0, err
	}

	ts = header.Time
	
	// 5. Save to both caches
	d.cacheMu.Lock()
	d.blockCache[blockNumber] = ts
	d.cacheMu.Unlock()

	if d.blockRepo != nil {
		_ = d.blockRepo.Insert(blockNumber, ts)
	}

	return ts, nil
}

// DecodeSwap parses a raw log into a SwapEvent.
func (d *Decoder) DecodeSwap(log ethtypes.Log) (*domain.SwapEvent, error) {
	if len(log.Topics) < 3 {
		return nil, fmt.Errorf("swap event requires at least 3 topics, got %d", len(log.Topics))
	}

	if !IsSwapEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a swap event: topic %s", log.Topics[0].Hex())
	}

	sender := common.BytesToAddress(log.Topics[1].Bytes())
	recipient := common.BytesToAddress(log.Topics[2].Bytes())

	unpacked, err := PoolABI.Unpack("Swap", log.Data)
	if err != nil {
		return nil, fmt.Errorf("unpack swap data: %w", err)
	}

	if len(unpacked) != 5 {
		return nil, fmt.Errorf("expected 5 unpacked values, got %d", len(unpacked))
	}

	amount0, ok := unpacked[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount0 is not *big.Int")
	}
	amount1, ok := unpacked[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount1 is not *big.Int")
	}
	sqrtPriceX96, ok := unpacked[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("sqrtPriceX96 is not *big.Int")
	}
	liquidity, ok := unpacked[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("liquidity is not *big.Int")
	}
	tickBig, ok := unpacked[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("tick is not *big.Int")
	}

	timestamp, err := d.getBlockTimestamp(log.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("get block timestamp %d: %w", log.BlockNumber, err)
	}

	return &domain.SwapEvent{
		PoolAddress:  log.Address,
		BlockNumber:  log.BlockNumber,
		TxHash:       log.TxHash,
		LogIndex:     log.Index,
		Timestamp:    int64(timestamp),
		Sender:       sender,
		Recipient:    recipient,
		Amount0:      amount0,
		Amount1:      amount1,
		SqrtPriceX96: sqrtPriceX96,
		Liquidity:    liquidity,
		Tick:         int32(tickBig.Int64()),
	}, nil
}

// DecodeMint parses a raw log into a MintEvent.
func (d *Decoder) DecodeMint(log ethtypes.Log) (*domain.MintEvent, error) {
	if len(log.Topics) < 4 {
		return nil, fmt.Errorf("mint event requires at least 4 topics, got %d", len(log.Topics))
	}

	if !IsMintEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a mint event: topic %s", log.Topics[0].Hex())
	}

	owner := common.BytesToAddress(log.Topics[1].Bytes())
	tickLower := int32(new(big.Int).SetBytes(log.Topics[2].Bytes()).Int64())
	tickUpper := int32(new(big.Int).SetBytes(log.Topics[3].Bytes()).Int64())

	if tickLower > 8388607 {
		tickLower = tickLower - 16777216
	}
	if tickUpper > 8388607 {
		tickUpper = tickUpper - 16777216
	}

	unpacked, err := PoolABI.Unpack("Mint", log.Data)
	if err != nil {
		return nil, fmt.Errorf("unpack mint data: %w", err)
	}

	if len(unpacked) != 4 {
		return nil, fmt.Errorf("expected 4 unpacked values, got %d", len(unpacked))
	}

	sender, ok := unpacked[0].(common.Address)
	if !ok {
		return nil, fmt.Errorf("sender is not common.Address")
	}
	amount, ok := unpacked[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount is not *big.Int")
	}
	amount0, ok := unpacked[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount0 is not *big.Int")
	}
	amount1, ok := unpacked[3].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount1 is not *big.Int")
	}

	timestamp, err := d.getBlockTimestamp(log.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("get block timestamp %d: %w", log.BlockNumber, err)
	}

	return &domain.MintEvent{
		PoolAddress: log.Address,
		BlockNumber: log.BlockNumber,
		TxHash:      log.TxHash,
		LogIndex:    log.Index,
		Timestamp:   int64(timestamp),
		Sender:      sender,
		Owner:       owner,
		TickLower:   tickLower,
		TickUpper:   tickUpper,
		Amount:      amount,
		Amount0:     amount0,
		Amount1:     amount1,
	}, nil
}

// DecodeBurn parses a raw log into a BurnEvent.
func (d *Decoder) DecodeBurn(log ethtypes.Log) (*domain.BurnEvent, error) {
	if len(log.Topics) < 4 {
		return nil, fmt.Errorf("burn event requires at least 4 topics, got %d", len(log.Topics))
	}

	if !IsBurnEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a burn event: topic %s", log.Topics[0].Hex())
	}

	owner := common.BytesToAddress(log.Topics[1].Bytes())
	tickLower := int32(new(big.Int).SetBytes(log.Topics[2].Bytes()).Int64())
	tickUpper := int32(new(big.Int).SetBytes(log.Topics[3].Bytes()).Int64())

	if tickLower > 8388607 {
		tickLower = tickLower - 16777216
	}
	if tickUpper > 8388607 {
		tickUpper = tickUpper - 16777216
	}

	unpacked, err := PoolABI.Unpack("Burn", log.Data)
	if err != nil {
		return nil, fmt.Errorf("unpack burn data: %w", err)
	}

	if len(unpacked) != 3 {
		return nil, fmt.Errorf("expected 3 unpacked values, got %d", len(unpacked))
	}

	amount, ok := unpacked[0].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount is not *big.Int")
	}
	amount0, ok := unpacked[1].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount0 is not *big.Int")
	}
	amount1, ok := unpacked[2].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("amount1 is not *big.Int")
	}

	timestamp, err := d.getBlockTimestamp(log.BlockNumber)
	if err != nil {
		return nil, fmt.Errorf("get block timestamp %d: %w", log.BlockNumber, err)
	}

	return &domain.BurnEvent{
		PoolAddress: log.Address,
		BlockNumber: log.BlockNumber,
		TxHash:      log.TxHash,
		LogIndex:    log.Index,
		Timestamp:   int64(timestamp),
		Owner:       owner,
		TickLower:   tickLower,
		TickUpper:   tickUpper,
		Amount:      amount,
		Amount0:     amount0,
		Amount1:     amount1,
	}, nil
}

// CanDecode checks if a log is a Swap, Mint, or Burn event.
func (d *Decoder) CanDecode(log ethtypes.Log) bool {
	if len(log.Topics) == 0 {
		return false
	}
	return IsSwapEvent(log.Topics[0]) || IsMintEvent(log.Topics[0]) || IsBurnEvent(log.Topics[0])
}
