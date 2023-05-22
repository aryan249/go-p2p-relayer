package testutil

import (
	"math/big"
	"time"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func SampleBuyOrder(id string, price, amount int64) *types.Order {
	return &types.Order{
		ID: id, Pair: "ETH/USDC", Side: types.SideBuy,
		Price: big.NewInt(price), Amount: big.NewInt(amount),
		Trader: "test-buyer", Nonce: 1, CreatedAt: time.Now(),
	}
}

func SampleSellOrder(id string, price, amount int64) *types.Order {
	return &types.Order{
		ID: id, Pair: "ETH/USDC", Side: types.SideSell,
		Price: big.NewInt(price), Amount: big.NewInt(amount),
		Trader: "test-seller", Nonce: 1, CreatedAt: time.Now(),
	}
}
