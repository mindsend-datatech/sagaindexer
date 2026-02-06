package grpc

import (
	"context"
	"math/big"
	"testing"

	"sagaindexer/gen/proto/tracker/v1"
	"sagaindexer/services/tracker/internal/domain"
	"sagaindexer/services/tracker/internal/repository"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestServer(t *testing.T) (*Server, *repository.DB) {
	db, err := repository.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })

	eventRepo := repository.NewEventRepository(db)
	checkpointRepo := repository.NewCheckpointRepository(db)

	server := NewServer(eventRepo, checkpointRepo)
	return server, db
}

func TestServer_GetEvents_Swaps(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert test data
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
	err := server.eventRepo.InsertSwap(swap)
	require.NoError(t, err)

	req := &trackerv1.GetEventsRequest{
		PoolAddress: pool.Hex(),
		FromBlock:   18000000,
		ToBlock:     18000000,
		EventTypes:  []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_SWAP},
	}

	resp, err := server.GetEvents(ctx, req)
	require.NoError(t, err)
	require.Len(t, resp.Events, 1)

	event := resp.Events[0]
	assert.Equal(t, trackerv1.EventType_EVENT_TYPE_SWAP, event.Type)
	assert.NotNil(t, event.GetSwap())
	assert.Equal(t, pool.Hex(), event.GetSwap().PoolAddress)
	assert.Equal(t, uint64(18000000), event.GetSwap().BlockNumber)
}

func TestServer_GetEvents_Mints(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert test data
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
	err := server.eventRepo.InsertMint(mint)
	require.NoError(t, err)

	req := &trackerv1.GetEventsRequest{
		PoolAddress: pool.Hex(),
		FromBlock:   18000000,
		ToBlock:     18000002,
		EventTypes:  []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_MINT},
	}

	resp, err := server.GetEvents(ctx, req)
	require.NoError(t, err)
	require.Len(t, resp.Events, 1)

	event := resp.Events[0]
	assert.Equal(t, trackerv1.EventType_EVENT_TYPE_MINT, event.Type)
	assert.NotNil(t, event.GetMint())
	assert.Equal(t, int32(-887220), event.GetMint().TickLower)
	assert.Equal(t, int32(887220), event.GetMint().TickUpper)
}

func TestServer_GetEvents_Burns(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert test data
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
	err := server.eventRepo.InsertBurn(burn)
	require.NoError(t, err)

	req := &trackerv1.GetEventsRequest{
		PoolAddress: pool.Hex(),
		FromBlock:   18000000,
		ToBlock:     18000005,
		EventTypes:  []trackerv1.EventType{trackerv1.EventType_EVENT_TYPE_BURN},
	}

	resp, err := server.GetEvents(ctx, req)
	require.NoError(t, err)
	require.Len(t, resp.Events, 1)

	event := resp.Events[0]
	assert.Equal(t, trackerv1.EventType_EVENT_TYPE_BURN, event.Type)
	assert.NotNil(t, event.GetBurn())
	assert.Equal(t, int32(-887220), event.GetBurn().TickLower)
}

func TestServer_GetEvents_AllTypes(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	pool := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")

	// Insert swap
	swap := &domain.SwapEvent{
		PoolAddress:  pool,
		BlockNumber:  18000000,
		TxHash:       common.HexToHash("0x1234567890abcdef1234567890abcdef1234567890abcdef1234567890abcdef"),
		LogIndex:     0,
		Amount0:      big.NewInt(-1000000),
		Amount1:      big.NewInt(500000000000000000),
		SqrtPriceX96: big.NewInt(1234567890123456789),
		Liquidity:    big.NewInt(1000000000000),
	}
	require.NoError(t, server.eventRepo.InsertSwap(swap))

	// Insert mint
	mint := &domain.MintEvent{
		PoolAddress: pool,
		BlockNumber: 18000001,
		TxHash:      common.HexToHash("0xabcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"),
		LogIndex:    1,
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}
	require.NoError(t, server.eventRepo.InsertMint(mint))

	// Insert burn
	burn := &domain.BurnEvent{
		PoolAddress: pool,
		BlockNumber: 18000002,
		TxHash:      common.HexToHash("0xfedcba0987654321fedcba0987654321fedcba0987654321fedcba0987654321"),
		LogIndex:    2,
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      big.NewInt(5000000000000),
		Amount0:     big.NewInt(1000000),
		Amount1:     big.NewInt(500000000000000000),
	}
	require.NoError(t, server.eventRepo.InsertBurn(burn))

	// Request all types (empty EventTypes = all)
	req := &trackerv1.GetEventsRequest{
		PoolAddress: pool.Hex(),
		FromBlock:   18000000,
		ToBlock:     18000005,
		EventTypes:  []trackerv1.EventType{},
	}

	resp, err := server.GetEvents(ctx, req)
	require.NoError(t, err)
	assert.Len(t, resp.Events, 3)
}

func TestServer_GetCheckpoints(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	pool1 := common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	pool2 := common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")

	// Save checkpoints
	cp1 := &domain.Checkpoint{PoolAddress: pool1, BlockNumber: 18000000}
	cp2 := &domain.Checkpoint{PoolAddress: pool2, BlockNumber: 18000100}
	require.NoError(t, server.checkpointRepo.Save(cp1))
	require.NoError(t, server.checkpointRepo.Save(cp2))

	req := &trackerv1.GetCheckpointsRequest{}
	resp, err := server.GetCheckpoints(ctx, req)
	require.NoError(t, err)
	assert.Len(t, resp.Checkpoints, 2)
}

func TestServer_GetEvents_InvalidPool(t *testing.T) {
	server, _ := setupTestServer(t)
	ctx := context.Background()

	req := &trackerv1.GetEventsRequest{
		PoolAddress: "invalid-address",
		FromBlock:   18000000,
		ToBlock:     18000000,
	}

	_, err := server.GetEvents(ctx, req)
	assert.Error(t, err)
}
