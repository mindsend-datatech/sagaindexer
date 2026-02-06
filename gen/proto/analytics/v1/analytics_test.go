package analyticsv1

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
)

func TestTWAPRequest_Serialization(t *testing.T) {
	req := &TWAPRequest{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TimeRange:   TimeRange_TIME_RANGE_24H,
		EndBlock:    18001000,
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &TWAPRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, req.TimeRange, decoded.TimeRange)
	assert.Equal(t, req.EndBlock, decoded.EndBlock)
}

func TestTWAPResponse_Serialization(t *testing.T) {
	resp := &TWAPResponse{
		PoolAddress:    "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		Twap:           "1850.50",
		TwapInverse:    "0.000540",
		StartBlock:     18000000,
		EndBlock:       18001000,
		StartTimestamp: 1699990000,
		EndTimestamp:   1699999999,
		DataPoints:     500,
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &TWAPResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, resp.Twap, decoded.Twap)
	assert.Equal(t, resp.TwapInverse, decoded.TwapInverse)
	assert.Equal(t, resp.StartBlock, decoded.StartBlock)
	assert.Equal(t, resp.EndBlock, decoded.EndBlock)
	assert.Equal(t, resp.DataPoints, decoded.DataPoints)
}

func TestTimeRange_Values(t *testing.T) {
	assert.Equal(t, int32(0), int32(TimeRange_TIME_RANGE_UNSPECIFIED))
	assert.Equal(t, int32(1), int32(TimeRange_TIME_RANGE_1H))
	assert.Equal(t, int32(2), int32(TimeRange_TIME_RANGE_24H))
	assert.Equal(t, int32(3), int32(TimeRange_TIME_RANGE_7D))
	assert.Equal(t, int32(4), int32(TimeRange_TIME_RANGE_30D))
}

func TestTickLiquidity_Serialization(t *testing.T) {
	tick := &TickLiquidity{
		TickLower:  -100,
		TickUpper:  100,
		Liquidity:  "1000000000000",
		PriceLower: "1800.00",
		PriceUpper: "1900.00",
	}

	data, err := proto.Marshal(tick)
	require.NoError(t, err)

	decoded := &TickLiquidity{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, tick.TickLower, decoded.TickLower)
	assert.Equal(t, tick.TickUpper, decoded.TickUpper)
	assert.Equal(t, tick.Liquidity, decoded.Liquidity)
	assert.Equal(t, tick.PriceLower, decoded.PriceLower)
	assert.Equal(t, tick.PriceUpper, decoded.PriceUpper)
}

func TestLiquidityDistributionRequest_Serialization(t *testing.T) {
	req := &LiquidityDistributionRequest{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TickSpacing: 60,
		RangeTicks:  100,
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &LiquidityDistributionRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, req.TickSpacing, decoded.TickSpacing)
	assert.Equal(t, req.RangeTicks, decoded.RangeTicks)
}

func TestLiquidityDistributionResponse_WithTicks(t *testing.T) {
	resp := &LiquidityDistributionResponse{
		PoolAddress:    "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		CurrentTick:    -200000,
		CurrentPrice:   "1850.50",
		TotalLiquidity: "5000000000000",
		Ticks: []*TickLiquidity{
			{TickLower: -200100, TickUpper: -200000, Liquidity: "1000000000000"},
			{TickLower: -200000, TickUpper: -199900, Liquidity: "2000000000000"},
			{TickLower: -199900, TickUpper: -199800, Liquidity: "2000000000000"},
		},
		BlockNumber: 18001000,
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &LiquidityDistributionResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, resp.CurrentTick, decoded.CurrentTick)
	assert.Equal(t, resp.CurrentPrice, decoded.CurrentPrice)
	assert.Len(t, decoded.Ticks, 3)
}

func TestPoolStatsRequest_Serialization(t *testing.T) {
	req := &PoolStatsRequest{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		TimeRange:   TimeRange_TIME_RANGE_7D,
	}

	data, err := proto.Marshal(req)
	require.NoError(t, err)

	decoded := &PoolStatsRequest{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, req.PoolAddress, decoded.PoolAddress)
	assert.Equal(t, req.TimeRange, decoded.TimeRange)
}

func TestPoolStatsResponse_Serialization(t *testing.T) {
	resp := &PoolStatsResponse{
		PoolAddress: "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8",
		SwapCount:   10000,
		MintCount:   500,
		BurnCount:   300,
		Volume0:     "1000000000000",
		Volume1:     "500000000000000000000",
		Fees0:       "3000000000",
		Fees1:       "1500000000000000000",
		TimeRange:   TimeRange_TIME_RANGE_7D,
		FromBlock:   17900000,
		ToBlock:     18000000,
	}

	data, err := proto.Marshal(resp)
	require.NoError(t, err)

	decoded := &PoolStatsResponse{}
	err = proto.Unmarshal(data, decoded)
	require.NoError(t, err)

	assert.Equal(t, resp.SwapCount, decoded.SwapCount)
	assert.Equal(t, resp.MintCount, decoded.MintCount)
	assert.Equal(t, resp.BurnCount, decoded.BurnCount)
	assert.Equal(t, resp.Volume0, decoded.Volume0)
	assert.Equal(t, resp.Fees0, decoded.Fees0)
}
