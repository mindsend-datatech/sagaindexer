package config

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoad_Success(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Setenv("POOL_ADDRESSES", "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	os.Setenv("DB_PATH", "/tmp/test.db")
	os.Setenv("START_BLOCK", "18000000")
	defer func() {
		os.Unsetenv("RPC_URL")
		os.Unsetenv("POOL_ADDRESSES")
		os.Unsetenv("DB_PATH")
		os.Unsetenv("START_BLOCK")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "https://mainnet.infura.io/v3/test", cfg.RPCURL)
	assert.Equal(t, "/tmp/test.db", cfg.DBPath)
	assert.Len(t, cfg.Pools, 1)
	assert.Equal(t, uint64(18000000), cfg.StartBlock)
}

func TestLoad_MissingRPCURL(t *testing.T) {
	os.Unsetenv("RPC_URL")
	os.Setenv("POOL_ADDRESSES", "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	defer os.Unsetenv("POOL_ADDRESSES")

	_, err := Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "RPC_URL")
}

func TestLoad_MissingPoolAddresses(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Unsetenv("POOL_ADDRESSES")
	defer os.Unsetenv("RPC_URL")

	_, err := Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "POOL_ADDRESSES")
}

func TestLoad_DefaultDBPath(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Setenv("POOL_ADDRESSES", "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	os.Unsetenv("DB_PATH")
	defer func() {
		os.Unsetenv("RPC_URL")
		os.Unsetenv("POOL_ADDRESSES")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Equal(t, "./tracker.db", cfg.DBPath)
}

func TestLoad_InvalidPoolAddress(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Setenv("POOL_ADDRESSES", "not_a_valid_address")
	defer func() {
		os.Unsetenv("RPC_URL")
		os.Unsetenv("POOL_ADDRESSES")
	}()

	_, err := Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid pool address")
}

func TestLoad_InvalidStartBlock(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Setenv("POOL_ADDRESSES", "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8")
	os.Setenv("START_BLOCK", "not_a_number")
	defer func() {
		os.Unsetenv("RPC_URL")
		os.Unsetenv("POOL_ADDRESSES")
		os.Unsetenv("START_BLOCK")
	}()

	_, err := Load()
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "START_BLOCK")
}

func TestLoad_MultiplePools(t *testing.T) {
	os.Setenv("RPC_URL", "https://mainnet.infura.io/v3/test")
	os.Setenv("POOL_ADDRESSES", "0x8ad599c3A0ff1De082011EFDDc58f1908eb6e6D8,0x88e6A0c2dDD26FEEb64F039a2c41296FcB3f5640")
	defer func() {
		os.Unsetenv("RPC_URL")
		os.Unsetenv("POOL_ADDRESSES")
	}()

	cfg, err := Load()
	require.NoError(t, err)

	assert.Len(t, cfg.Pools, 2)
}
