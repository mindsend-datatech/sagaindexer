package trackerv1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestSwapEvent_Serialization(t *testing.T) {
	original := &SwapEvent{
		PoolAddress:  "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		BlockNumber:  18000000,
		TxHash:       "0x1234567890abcdef",
		LogIndex:     5,
		Sender:       "0xE592427A0AEce92De3Edee1F18E0157C05861564",
		Recipient:    "0xDef1C0ded9bec7F1a1670819833240f027b25EfF",
		Amount0:      "-1000000",
		Amount1:      "500000000000000000",
		SqrtPriceX96: "1234567890123456789",
		Liquidity:    "1000000000000",
		Tick:         -200000,
		Timestamp:    1699999999,
	}

	// Serialize
	data, err := proto.Marshal(original)
	require.NoError(t, err)
	assert.NotEmpty(t, data)

	// Deserialize
	decoded := &SwapEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	// Verify all fields
	assert.Equal(t, original.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, original.BlockNumber, decoded.BlockNumber)
	assert.Equal(t, original.TxHash, decoded.TxHash)
	assert.Equal(t, original.LogIndex, decoded.LogIndex)
	assert.Equal(t, original.Sender, decoded.Sender)
	assert.Equal(t, original.Recipient, decoded.Recipient)
	assert.Equal(t, original.Amount0, decoded.Amount0)
	assert.Equal(t, original.Amount1, decoded.Amount1)
	assert.Equal(t, original.SqrtPriceX96, decoded.SqrtPriceX96)
	assert.Equal(t, original.Liquidity, decoded.Liquidity)
	assert.Equal(t, original.Tick, decoded.Tick)
	assert.Equal(t, original.Timestamp, decoded.Timestamp)
}

func TestMintEvent_Serialization(t *testing.T) {
	original := &MintEvent{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		BlockNumber: 18000001,
		TxHash:      "0xabcdef1234567890",
		LogIndex:    2,
		Sender:      "0xC36442b4a4522E871399CD717aBDD847Ab11FE88",
		Owner:       "0xDef1C0ded9bec7F1a1670819833240f027b25EfF",
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      "5000000000000",
		Amount0:     "1000000",
		Amount1:     "500000000000000000",
		Timestamp:   1699999999,
	}

	// Serialize
	data, err := proto.Marshal(original)
	require.NoError(t, err)

	// Deserialize
	decoded := &MintEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, original.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, original.TickLower, decoded.TickLower)
	assert.Equal(t, original.TickUpper, decoded.TickUpper)
	assert.Equal(t, original.Amount, decoded.Amount)
}

func TestBurnEvent_Serialization(t *testing.T) {
	original := &BurnEvent{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		BlockNumber: 18000002,
		TxHash:      "0xburnhash123456",
		LogIndex:    3,
		Owner:       "0xDef1C0ded9bec7F1a1670819833240f027b25EfF",
		TickLower:   -887220,
		TickUpper:   887220,
		Amount:      "2500000000000",
		Amount0:     "500000",
		Amount1:     "250000000000000000",
		Timestamp:   1699999999,
	}

	data, err := proto.Marshal(original)
	require.NoError(t, err)

	decoded := &BurnEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, original.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, original.Owner, decoded.Owner)
	assert.Equal(t, original.Amount, decoded.Amount)
}

func TestPoolEvent_OneofSwap(t *testing.T) {
	swap := &SwapEvent{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		BlockNumber: 18000000,
		Tick:        -200000,
	}

	event := &PoolEvent{
		Type:  EventType_EVENT_TYPE_SWAP,
		Event: &PoolEvent_Swap{Swap: swap},
	}

	data, err := proto.Marshal(event)
	require.NoError(t, err)

	decoded := &PoolEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, EventType_EVENT_TYPE_SWAP, decoded.Type)
	assert.NotNil(t, decoded.GetSwap())
	assert.Equal(t, swap.PoolAddress, decoded.GetSwap().PoolAddress)
	assert.Equal(t, swap.Tick, decoded.GetSwap().Tick)
}

func TestPoolEvent_OneofMint(t *testing.T) {
	mint := &MintEvent{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TickLower:   -100,
		TickUpper:   100,
	}

	event := &PoolEvent{
		Type:  EventType_EVENT_TYPE_MINT,
		Event: &PoolEvent_Mint{Mint: mint},
	}

	data, err := proto.Marshal(event)
	require.NoError(t, err)

	decoded := &PoolEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, EventType_EVENT_TYPE_MINT, decoded.Type)
	assert.NotNil(t, decoded.GetMint())
	assert.Nil(t, decoded.GetSwap())
}

func TestPoolEvent_OneofBurn(t *testing.T) {
	burn := &BurnEvent{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TickLower:   -100,
		TickUpper:   100,
	}

	event := &PoolEvent{
		Type:  EventType_EVENT_TYPE_BURN,
		Event: &PoolEvent_Burn{Burn: burn},
	}

	data, err := proto.Marshal(event)
	require.NoError(t, err)

	decoded := &PoolEvent{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, EventType_EVENT_TYPE_BURN, decoded.Type)
	assert.NotNil(t, decoded.GetBurn())
}

func TestGetEventsRequest_Serialization(t *testing.T) {
	req := &GetEventsRequest{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		FromBlock:   18000000,
		ToBlock:     18001000,
		EventTypes:  []EventType{EventType_EVENT_TYPE_SWAP, EventType_EVENT_TYPE_MINT},
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &GetEventsRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, req.FromBlock, decoded.FromBlock)
	assert.Equal(t, req.ToBlock, decoded.ToBlock)
	assert.Len(t, decoded.EventTypes, 2)
}

func TestGetEventsResponse_WithMultipleEvents(t *testing.T) {
	resp := &GetEventsResponse{
		Events: []*PoolEvent{
			{Type: EventType_EVENT_TYPE_SWAP, Event: &PoolEvent_Swap{Swap: &SwapEvent{BlockNumber: 1}}},
			{Type: EventType_EVENT_TYPE_MINT, Event: &PoolEvent_Mint{Mint: &MintEvent{BlockNumber: 2}}},
			{Type: EventType_EVENT_TYPE_BURN, Event: &PoolEvent_Burn{Burn: &BurnEvent{BlockNumber: 3}}},
		},
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &GetEventsResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Len(t, decoded.Events, 3)
	assert.Equal(t, EventType_EVENT_TYPE_SWAP, decoded.Events[0].Type)
	assert.Equal(t, EventType_EVENT_TYPE_MINT, decoded.Events[1].Type)
	assert.Equal(t, EventType_EVENT_TYPE_BURN, decoded.Events[2].Type)
}

func TestEventType_Values(t *testing.T) {
	assert.Equal(t, int32(0), int32(EventType_EVENT_TYPE_UNSPECIFIED))
	assert.Equal(t, int32(1), int32(EventType_EVENT_TYPE_SWAP))
	assert.Equal(t, int32(2), int32(EventType_EVENT_TYPE_MINT))
	assert.Equal(t, int32(3), int32(EventType_EVENT_TYPE_BURN))
}

func TestCheckpointInfo_Serialization(t *testing.T) {
	cp := &CheckpointInfo{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		BlockNumber: 18000000,
		UpdatedAt:   1699999999,
	}

	data, err := proto.Marshal(cp)
	require.NoError(t, err)

	decoded := &CheckpointInfo{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, cp.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, cp.BlockNumber, decoded.BlockNumber)
	assert.Equal(t, cp.UpdatedAt, decoded.UpdatedAt)
}
