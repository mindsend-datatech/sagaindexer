package subscriber

import (
	"fmt"
	"math/big"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// Decoder parses raw Ethereum logs into domain events.
type Decoder struct{}

// NewDecoder creates a new event decoder.
func NewDecoder() *Decoder {
	return &Decoder{}
}

// DecodeSwap parses a raw log into a SwapEvent.
// Returns error if the log is not a valid Swap event.
func (d *Decoder) DecodeSwap(log types.Log) (*domain.SwapEvent, error) {
	if len(log.Topics) < 3 {
		return nil, fmt.Errorf("swap event requires at least 3 topics, got %d", len(log.Topics))
	}

	if !IsSwapEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a swap event: topic %s", log.Topics[0].Hex())
	}

	// Indexed parameters are in topics
	sender := common.BytesToAddress(log.Topics[1].Bytes())
	recipient := common.BytesToAddress(log.Topics[2].Bytes())

	// Unpack non-indexed parameters from data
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

	// tick is int24, which comes as *big.Int
	tickBig, ok := unpacked[4].(*big.Int)
	if !ok {
		return nil, fmt.Errorf("tick is not *big.Int")
	}

	return &domain.SwapEvent{
		PoolAddress:  log.Address,
		BlockNumber:  log.BlockNumber,
		TxHash:       log.TxHash,
		LogIndex:     log.Index,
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
// Returns error if the log is not a valid Mint event.
func (d *Decoder) DecodeMint(log types.Log) (*domain.MintEvent, error) {
	if len(log.Topics) < 4 {
		return nil, fmt.Errorf("mint event requires at least 4 topics, got %d", len(log.Topics))
	}

	if !IsMintEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a mint event: topic %s", log.Topics[0].Hex())
	}

	// Indexed parameters are in topics
	owner := common.BytesToAddress(log.Topics[1].Bytes())

	// tickLower and tickUpper are indexed int24 values
	tickLower := int32(new(big.Int).SetBytes(log.Topics[2].Bytes()).Int64())
	tickUpper := int32(new(big.Int).SetBytes(log.Topics[3].Bytes()).Int64())

	// Handle negative ticks (int24 sign extension)
	if tickLower > 8388607 {
		tickLower = tickLower - 16777216
	}
	if tickUpper > 8388607 {
		tickUpper = tickUpper - 16777216
	}

	// Unpack non-indexed parameters from data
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

	return &domain.MintEvent{
		PoolAddress: log.Address,
		BlockNumber: log.BlockNumber,
		TxHash:      log.TxHash,
		LogIndex:    log.Index,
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
// Returns error if the log is not a valid Burn event.
func (d *Decoder) DecodeBurn(log types.Log) (*domain.BurnEvent, error) {
	if len(log.Topics) < 4 {
		return nil, fmt.Errorf("burn event requires at least 4 topics, got %d", len(log.Topics))
	}

	if !IsBurnEvent(log.Topics[0]) {
		return nil, fmt.Errorf("not a burn event: topic %s", log.Topics[0].Hex())
	}

	// Indexed parameters are in topics
	owner := common.BytesToAddress(log.Topics[1].Bytes())

	// tickLower and tickUpper are indexed int24 values
	tickLower := int32(new(big.Int).SetBytes(log.Topics[2].Bytes()).Int64())
	tickUpper := int32(new(big.Int).SetBytes(log.Topics[3].Bytes()).Int64())

	// Handle negative ticks (int24 sign extension)
	if tickLower > 8388607 {
		tickLower = tickLower - 16777216
	}
	if tickUpper > 8388607 {
		tickUpper = tickUpper - 16777216
	}

	// Unpack non-indexed parameters from data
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

	return &domain.BurnEvent{
		PoolAddress: log.Address,
		BlockNumber: log.BlockNumber,
		TxHash:      log.TxHash,
		LogIndex:    log.Index,
		Owner:       owner,
		TickLower:   tickLower,
		TickUpper:   tickUpper,
		Amount:      amount,
		Amount0:     amount0,
		Amount1:     amount1,
	}, nil
}

// CanDecode checks if a log is a Swap, Mint, or Burn event.
func (d *Decoder) CanDecode(log types.Log) bool {
	if len(log.Topics) == 0 {
		return false
	}
	return IsSwapEvent(log.Topics[0]) || IsMintEvent(log.Topics[0]) || IsBurnEvent(log.Topics[0])
}
