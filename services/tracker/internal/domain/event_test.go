package domain

import (
	"math/big"
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
)

func mustParseBigInt(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		panic("invalid big.Int string: " + s)
	}
	return n
}

func TestSwapEvent_FieldsAreAccessible(t *testing.T) {
	poolAddr := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	txHash := common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef")

	swap := SwapEvent{
		PoolAddress:  poolAddr,
		BlockNumber:  18000000,
		TxHash:       txHash,
		LogIndex:     5,
		Sender:       common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564"),
		Recipient:    common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		Amount0:      big.NewInt(-1000000),
		Amount1:      big.NewInt(500000000000000000),
		SqrtPriceX96: mustParseBigInt("1234567890123456789012345678"),
		Liquidity:    big.NewInt(1000000000000),
		Tick:         -200000,
	}

	assert.Equal(t, poolAddr, swap.PoolAddress)
	assert.Equal(t, uint64(18000000), swap.BlockNumber)
	assert.Equal(t, txHash, swap.TxHash)
	assert.Equal(t, uint(5), swap.LogIndex)
	assert.Equal(t, int32(-200000), swap.Tick)
	assert.True(t, swap.Amount0.Sign() < 0, "Amount0 should be negative for token out")
	assert.True(t, swap.Amount1.Sign() > 0, "Amount1 should be positive for token in")
}

func TestMintEvent_FieldsAreAccessible(t *testing.T) {
	poolAddr := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	txHash := common.HexToHash("0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890")

	mint := MintEvent{
		PoolAddress: poolAddr,
		BlockNumber: 18000001,
		TxHash:      txHash,
		LogIndex:    2,
		Sender:      common.HexToAddress("0xC36442b4a4522E871399CD717aBDD847Ab11FE88"),
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}

	assert.Equal(t, poolAddr, mint.PoolAddress)
	assert.Equal(t, uint64(18000001), mint.BlockNumber)
	assert.Equal(t, txHash, mint.TxHash)
	assert.Equal(t, uint(2), mint.LogIndex)
	assert.Equal(t, int32(-887220), mint.TickLower)
	assert.Equal(t, int32(887220), mint.TickUpper)
	assert.True(t, mint.Amount.Sign() > 0, "Amount should be positive for minting")
}

func TestSwapEvent_NegativeAmounts(t *testing.T) {
	// In Uniswap V3, negative amounts indicate tokens leaving the pool (output)
	swap := SwapEvent{
		Amount0: big.NewInt(-1000000),
		Amount1: big.NewInt(500000000000000000),
	}

	// Amount0 negative means token0 is being sent out (sold)
	assert.True(t, swap.Amount0.Sign() < 0)
	// Amount1 positive means token1 is being received (bought)
	assert.True(t, swap.Amount1.Sign() > 0)
}

func TestMintEvent_TickRange(t *testing.T) {
	// Uniswap V3 ticks range from -887272 to 887272
	mint := MintEvent{
		TickLower: -887220,
		TickUpper: 887220,
	}

	assert.True(t, mint.TickLower < mint.TickUpper, "TickLower must be less than TickUpper")
	assert.True(t, mint.TickLower >= -887272, "TickLower must be >= MIN_TICK")
	assert.True(t, mint.TickUpper <= 887272, "TickUpper must be <= MAX_TICK")
}

func TestBurnEvent_FieldsAreAccessible(t *testing.T) {
	poolAddr := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	txHash := common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321")

	burn := BurnEvent{
		PoolAddress: poolAddr,
		BlockNumber: 18000002,
		TxHash:      txHash,
		LogIndex:    3,
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}

	assert.Equal(t, poolAddr, burn.PoolAddress)
	assert.Equal(t, uint64(18000002), burn.BlockNumber)
	assert.Equal(t, txHash, burn.TxHash)
	assert.Equal(t, uint(3), burn.LogIndex)
	assert.Equal(t, int32(-887220), burn.TickLower)
	assert.Equal(t, int32(887220), burn.TickUpper)
	assert.True(t, burn.Amount.Sign() > 0, "Amount should be positive for burning")
}

func TestBurnEvent_TickRange(t *testing.T) {
	burn := BurnEvent{
		TickLower: -887220,
		TickUpper: 887220,
	}

	assert.True(t, burn.TickLower < burn.TickUpper, "TickLower must be less than TickUpper")
	assert.True(t, burn.TickLower >= -887272, "TickLower must be >= MIN_TICK")
	assert.True(t, burn.TickUpper <= 887272, "TickUpper must be <= MAX_TICK")
}
