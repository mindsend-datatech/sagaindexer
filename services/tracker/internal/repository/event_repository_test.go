package repository

import (
	"math/big"
	"testing"

	"sagaindexer/services/tracker/internal/domain"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) (*DB, *EventRepository) {
	db, err := Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	return db, NewEventRepository(db)
}

func TestEventRepository_InsertAndGetSwap(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	swap := &domain.SwapEvent{
		PoolAddress:  pool,
		BlockNumber:  18000000,
		TxHash:       common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		LogIndex:     5,
		Sender:       common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564"),
		Recipient:    common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		Amount0:      big.NewInt(-1000000),
		Amount1:      big.NewInt(500000000000000000),
		SqrtPriceX96: big.NewInt(1234567890123456789),
		Liquidity:    big.NewInt(1000000000000),
		Tick:         -200000,
	}

	err := repo.InsertSwap(swap)
	require.NoError(t, err)

	events, err := repo.GetSwapsByPool(pool, 18000000, 18000000)
	require.NoError(t, err)
	require.Len(t, events, 1)

	got := events[0]
	assert.Equal(t, swap.PoolAddress, got.PoolAddress)
	assert.Equal(t, swap.BlockNumber, got.BlockNumber)
	assert.Equal(t, swap.TxHash, got.TxHash)
	assert.Equal(t, swap.LogIndex, got.LogIndex)
	assert.Equal(t, swap.Tick, got.Tick)
	assert.Equal(t, swap.Amount0.String(), got.Amount0.String())
	assert.Equal(t, swap.Amount1.String(), got.Amount1.String())
}

func TestEventRepository_InsertAndGetMint(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	mint := &domain.MintEvent{
		PoolAddress: pool,
		BlockNumber: 18000001,
		TxHash:      common.HexToHash("0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"),
		LogIndex:    2,
		Sender:      common.HexToAddress("0xC36442b4a4522E871399CD717aBDD847Ab11FE88"),
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}

	err := repo.InsertMint(mint)
	require.NoError(t, err)

	events, err := repo.GetMintsByPool(pool, 18000000, 18000002)
	require.NoError(t, err)
	require.Len(t, events, 1)

	got := events[0]
	assert.Equal(t, mint.PoolAddress, got.PoolAddress)
	assert.Equal(t, mint.BlockNumber, got.BlockNumber)
	assert.Equal(t, mint.TickLower, got.TickLower)
	assert.Equal(t, mint.TickUpper, got.TickUpper)
}

func TestEventRepository_DuplicateSwapFails(t *testing.T) {
	_, repo := setupTestDB(t)

	swap := &domain.SwapEvent{
		PoolAddress:  common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		BlockNumber:  18000000,
		TxHash:       common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		LogIndex:     5,
		Sender:       common.HexToAddress("0xE592427A0AEce92De3Edee1F18E0157C05861564"),
		Recipient:    common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		Amount0:      big.NewInt(-1000000),
		Amount1:      big.NewInt(500000000000000000),
		SqrtPriceX96: big.NewInt(1234567890123456789),
		Liquidity:    big.NewInt(1000000000000),
		Tick:         -200000,
	}

	err := repo.InsertSwap(swap)
	require.NoError(t, err)

	// Same tx_hash and log_index should fail
	err = repo.InsertSwap(swap)
	assert.Error(t, err)
}

func TestEventRepository_CountSwapsByPool(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	otherPool := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")

	// Insert 3 swaps for main pool
	for i := 0; i < 3; i++ {
		swap := &domain.SwapEvent{
			PoolAddress:  pool,
			BlockNumber:  uint64(18000000 + i),
			TxHash:       common.HexToHash("0x" + string(rune('a'+i)) + "234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
			LogIndex:     uint(i),
			Amount0:      big.NewInt(-1000000),
			Amount1:      big.NewInt(500000000000000000),
			SqrtPriceX96: big.NewInt(1234567890123456789),
			Liquidity:    big.NewInt(1000000000000),
		}
		require.NoError(t, repo.InsertSwap(swap))
	}

	// Insert 1 swap for other pool
	swap := &domain.SwapEvent{
		PoolAddress:  otherPool,
		BlockNumber:  18000000,
		TxHash:       common.HexToHash("0xdifferent234567890abcdef1234567890abcdef1234567890abcdef12345678"),
		LogIndex:     0,
		Amount0:      big.NewInt(-1000000),
		Amount1:      big.NewInt(500000000000000000),
		SqrtPriceX96: big.NewInt(1234567890123456789),
		Liquidity:    big.NewInt(1000000000000),
	}
	require.NoError(t, repo.InsertSwap(swap))

	count, err := repo.CountSwapsByPool(pool)
	require.NoError(t, err)
	assert.Equal(t, 3, count)

	count, err = repo.CountSwapsByPool(otherPool)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}

func TestEventRepository_GetSwapsBlockRange(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert swaps at different blocks
	blocks := []uint64{18000000, 18000010, 18000020, 18000030}
	for i, block := range blocks {
		swap := &domain.SwapEvent{
			PoolAddress:  pool,
			BlockNumber:  block,
			TxHash:       common.HexToHash("0x" + string(rune('a'+i)) + "234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
			LogIndex:     uint(i),
			Amount0:      big.NewInt(-1000000),
			Amount1:      big.NewInt(500000000000000000),
			SqrtPriceX96: big.NewInt(1234567890123456789),
			Liquidity:    big.NewInt(1000000000000),
		}
		require.NoError(t, repo.InsertSwap(swap))
	}

	// Query range that includes only 2 swaps
	events, err := repo.GetSwapsByPool(pool, 18000005, 18000025)
	require.NoError(t, err)
	assert.Len(t, events, 2)
	assert.Equal(t, uint64(18000010), events[0].BlockNumber)
	assert.Equal(t, uint64(18000020), events[1].BlockNumber)
}

func TestEventRepository_InsertAndGetBurn(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	burn := &domain.BurnEvent{
		PoolAddress: pool,
		BlockNumber: 18000002,
		TxHash:      common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321"),
		LogIndex:    3,
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}

	err := repo.InsertBurn(burn)
	require.NoError(t, err)

	events, err := repo.GetBurnsByPool(pool, 18000000, 18000005)
	require.NoError(t, err)
	require.Len(t, events, 1)

	got := events[0]
	assert.Equal(t, burn.PoolAddress, got.PoolAddress)
	assert.Equal(t, burn.BlockNumber, got.BlockNumber)
	assert.Equal(t, burn.TxHash, got.TxHash)
	assert.Equal(t, burn.LogIndex, got.LogIndex)
	assert.Equal(t, burn.Owner, got.Owner)
	assert.Equal(t, burn.TickLower, got.TickLower)
	assert.Equal(t, burn.TickUpper, got.TickUpper)
	assert.Equal(t, burn.Amount.String(), got.Amount.String())
	assert.Equal(t, burn.Amount0.String(), got.Amount0.String())
	assert.Equal(t, burn.Amount1.String(), got.Amount1.String())
}

func TestEventRepository_DuplicateBurnFails(t *testing.T) {
	_, repo := setupTestDB(t)

	burn := &domain.BurnEvent{
		PoolAddress: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"),
		BlockNumber: 18000002,
		TxHash:      common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321"),
		LogIndex:    3,
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}

	err := repo.InsertBurn(burn)
	require.NoError(t, err)

	// Same tx_hash and log_index should fail
	err = repo.InsertBurn(burn)
	assert.Error(t, err)
}

func TestEventRepository_CountBurnsByPool(t *testing.T) {
	_, repo := setupTestDB(t)

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	otherPool := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")

	// Insert 2 burns for main pool
	for i := 0; i < 2; i++ {
		burn := &domain.BurnEvent{
			PoolAddress: pool,
			BlockNumber: uint64(18000000 + i),
			TxHash:      common.HexToHash("0x" + string(rune('f'+i)) + "edcba0987654321fedcba0987654321fedcba0987654321fedcba098765432"),
			LogIndex:    uint(i),
			Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
			TickLower:   -887220,
			TickUpper:   887220,
			Amount:      big.NewInt(5000000000000),
			Amount0:     big.NewInt(1000000),
			Amount1:     big.NewInt(500000000000000000),
		}
		require.NoError(t, repo.InsertBurn(burn))
	}

	// Insert 1 burn for other pool
	burn := &domain.BurnEvent{
		PoolAddress: otherPool,
		BlockNumber: 18000000,
		TxHash:      common.HexToHash("0xother987654321fedcba0987654321fedcba0987654321fedcba09876543210"),
		LogIndex:    0,
		Owner:       common.HexToAddress("0xDef1C0ded9bec7F1a1670819833240f027b25EfF"),
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}
	require.NoError(t, repo.InsertBurn(burn))

	count, err := repo.CountBurnsByPool(pool)
	require.NoError(t, err)
	assert.Equal(t, 2, count)

	count, err = repo.CountBurnsByPool(otherPool)
	require.NoError(t, err)
	assert.Equal(t, 1, count)
}
