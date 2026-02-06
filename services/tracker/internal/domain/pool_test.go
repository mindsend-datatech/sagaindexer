package domain

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParsePoolAddresses_SingleAddress(t *testing.T) {
	addr := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"
	pools, err := ParsePoolAddresses(addr)

	require.NoError(t, err)
	require.Len(t, pools, 1)
	assert.Equal(t, common.HexToAddress(addr), pools[0].Address)
}

func TestParsePoolAddresses_MultipleAddresses(t *testing.T) {
	csv := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8,0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640"
	pools, err := ParsePoolAddresses(csv)

	require.NoError(t, err)
	require.Len(t, pools, 2)
	assert.Equal(t, common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8"), pools[0].Address)
	assert.Equal(t, common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640"), pools[1].Address)
}

func TestParsePoolAddresses_WithWhitespace(t *testing.T) {
	csv := "  0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8 , 0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640  "
	pools, err := ParsePoolAddresses(csv)

	require.NoError(t, err)
	require.Len(t, pools, 2)
}

func TestParsePoolAddresses_EmptyString(t *testing.T) {
	pools, err := ParsePoolAddresses("")

	require.NoError(t, err)
	assert.Nil(t, pools)
}

func TestParsePoolAddresses_InvalidAddress(t *testing.T) {
	csv := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8,not_a_valid_address"
	pools, err := ParsePoolAddresses(csv)

	assert.Error(t, err)
	assert.Nil(t, pools)
	assert.Contains(t, err.Error(), "invalid pool address")
}

func TestParsePoolAddresses_SkipsEmptyParts(t *testing.T) {
	csv := "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8,,0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640"
	pools, err := ParsePoolAddresses(csv)

	require.NoError(t, err)
	require.Len(t, pools, 2)
}

func TestPoolAddresses_ExtractsAddresses(t *testing.T) {
	pools := []Pool{
		{Address: common.HexToAddress("0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")},
		{Address: common.HexToAddress("0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")},
	}

	addrs := PoolAddresses(pools)

	require.Len(t, addrs, 2)
	assert.Equal(t, pools[0].Address, addrs[0])
	assert.Equal(t, pools[1].Address, addrs[1])
}

func TestPoolAddresses_EmptySlice(t *testing.T) {
	addrs := PoolAddresses(nil)
	assert.Empty(t, addrs)
}
