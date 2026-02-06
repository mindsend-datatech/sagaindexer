package subscriber

import (
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Uniswap V3 Pool event signatures
var (
	// Swap(address indexed sender, address indexed recipient, int256 amount0, int256 amount1, uint160 sqrtPriceX96, uint128 liquidity, int24 tick)
	SwapEventSig = crypto.Keccak256Hash([]byte("Swap(address,address,int256,int256,uint160,uint128,int24)"))

	// Mint(address sender, address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 amount, uint256 amount0, uint256 amount1)
	MintEventSig = crypto.Keccak256Hash([]byte("Mint(address,address,int24,int24,uint128,uint256,uint256)"))

	// Burn(address indexed owner, int24 indexed tickLower, int24 indexed tickUpper, uint128 amount, uint256 amount0, uint256 amount1)
	BurnEventSig = crypto.Keccak256Hash([]byte("Burn(address,int24,int24,uint128,uint256,uint256)"))
)

// UniswapV3PoolABI contains only the events we need for decoding
const UniswapV3PoolABIJSON = `[
	{
		"anonymous": false,
		"inputs": [
			{"indexed": true, "name": "sender", "type": "address"},
			{"indexed": true, "name": "recipient", "type": "address"},
			{"indexed": false, "name": "amount0", "type": "int256"},
			{"indexed": false, "name": "amount1", "type": "int256"},
			{"indexed": false, "name": "sqrtPriceX96", "type": "uint160"},
			{"indexed": false, "name": "liquidity", "type": "uint128"},
			{"indexed": false, "name": "tick", "type": "int24"}
		],
		"name": "Swap",
		"type": "event"
	},
	{
		"anonymous": false,
		"inputs": [
			{"indexed": false, "name": "sender", "type": "address"},
			{"indexed": true, "name": "owner", "type": "address"},
			{"indexed": true, "name": "tickLower", "type": "int24"},
			{"indexed": true, "name": "tickUpper", "type": "int24"},
			{"indexed": false, "name": "amount", "type": "uint128"},
			{"indexed": false, "name": "amount0", "type": "uint256"},
			{"indexed": false, "name": "amount1", "type": "uint256"}
		],
		"name": "Mint",
		"type": "event"
	},
	{
		"anonymous": false,
		"inputs": [
			{"indexed": true, "name": "owner", "type": "address"},
			{"indexed": true, "name": "tickLower", "type": "int24"},
			{"indexed": true, "name": "tickUpper", "type": "int24"},
			{"indexed": false, "name": "amount", "type": "uint128"},
			{"indexed": false, "name": "amount0", "type": "uint256"},
			{"indexed": false, "name": "amount1", "type": "uint256"}
		],
		"name": "Burn",
		"type": "event"
	}
]`

// PoolABI is the parsed Uniswap V3 Pool ABI for event decoding.
var PoolABI abi.ABI

func init() {
	var err error
	PoolABI, err = abi.JSON(strings.NewReader(UniswapV3PoolABIJSON))
	if err != nil {
		panic("failed to parse Uniswap V3 Pool ABI: " + err.Error())
	}
}

// IsSwapEvent checks if a log topic matches the Swap event signature.
func IsSwapEvent(topic common.Hash) bool {
	return topic == SwapEventSig
}

// IsMintEvent checks if a log topic matches the Mint event signature.
func IsMintEvent(topic common.Hash) bool {
	return topic == MintEventSig
}

// IsBurnEvent checks if a log topic matches the Burn event signature.
func IsBurnEvent(topic common.Hash) bool {
	return topic == BurnEventSig
}
