package main

import (
	"context"
	"math/big"
	"os"
	"path/filepath"
	"testing"

	"sagaindexer/services/tracker/internal/config"
	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRun_MissingConfig(t *testing.T) {
	// Ensure env vars are not set
	os.Unsetenv("RPC_URL")
	os.Unsetenv("POOL_ADDRESSES")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := run(ctx, cancel)
	assert.Error(t, err)
}

func TestRunWithConfig_InvalidDBPath(t *testing.T) {
	cfg := &config.Config{
		RPCURL: "https://mainnet.infura.io/v3/test",
		DBPath: "/nonexistent/path/to/db.sqlite",
		Pools: []domain.Pool{
			{Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := runWithConfig(ctx, cancel, cfg)
	assert.Error(t, err)
}

func TestRunWithConfig_InvalidRPCURL(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	cfg := &config.Config{
		RPCURL: "invalid-url",
		DBPath: dbPath,
		Pools: []domain.Pool{
			{Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")},
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	err := runWithConfig(ctx, cancel, cfg)
	assert.Error(t, err)
}

func TestPrintStats(t *testing.T) {
	db, err := repository.Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	eventRepo := repository.NewEventRepository(db)

	cfg := &config.Config{
		Pools: []domain.Pool{
			{Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")},
			{Address: common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")},
		},
	}

	// Should not panic with empty repos (prints "0 swaps, 0 mints, 0 burns")
	printStats(cfg, eventRepo)
}

func TestPrintStats_WithData(t *testing.T) {
	db, err := repository.Open(":memory:")
	require.NoError(t, err)
	defer db.Close()

	eventRepo := repository.NewEventRepository(db)
	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert some test data
	swap := &domain.SwapEvent{
		PoolAddress:  pool,
		BlockNumber:  18000000,
		TxHash:       common.HexToHash("0x1234"),
		LogIndex:     0,
		Amount0:      big.NewInt(-1000),
		Amount1:      big.NewInt(1000),
		SqrtPriceX96: big.NewInt(1000),
		Liquidity:    big.NewInt(1000),
	}
	err = eventRepo.InsertSwap(swap)
	require.NoError(t, err)

	cfg := &config.Config{
		Pools: []domain.Pool{
			{Address: pool},
		},
	}

	// Should print "1 swaps, 0 mints, 0 burns"
	printStats(cfg, eventRepo)

	count, _ := eventRepo.CountSwapsByPool(pool)
	assert.Equal(t, 1, count)
}
