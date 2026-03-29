package domain

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
)

// SwapEvent represents a Uniswap V3 Swap event.
// Emitted when tokens are swapped through a pool.
type SwapEvent struct {
	PoolAddress common.Address
	BlockNumber uint64
	TxHash      common.Hash
	LogIndex    uint
	Timestamp   int64 // Add this field

	Sender       common.Address
	Recipient    common.Address
	Amount0      *big.Int // Can be negative (token out)
	Amount1      *big.Int // Can be negative (token out)
	SqrtPriceX96 *big.Int
	Liquidity    *big.Int
	Tick         int32
}

// MintEvent represents a Uniswap V3 Mint event.
// Emitted when liquidity is added to a position.
type MintEvent struct {
	PoolAddress common.Address
	BlockNumber uint64
	TxHash      common.Hash
	LogIndex    uint
	Timestamp   int64 // Add this field

	Sender    common.Address
	Owner     common.Address
	TickLower int32
	TickUpper int32
	Amount    *big.Int
	Amount0   *big.Int
	Amount1   *big.Int
}

// BurnEvent represents a Uniswap V3 Burn event.
// Emitted when liquidity is removed from a position.
type BurnEvent struct {
	PoolAddress common.Address
	BlockNumber uint64
	TxHash      common.Hash
	LogIndex    uint
	Timestamp   int64 // Add this field

	Owner     common.Address
	TickLower int32
	TickUpper int32
	Amount    *big.Int
	Amount0   *big.Int
	Amount1   *big.Int
}
