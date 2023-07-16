package testutil

import (
	"math/big"
	"time"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// SampleBuyOrder returns a sample buy order for testing.
func SampleBuyOrder(id string, price, amount int64) *types.Order {
	return &types.Order{
		ID:        id,
		Pair:      "ETH/USDC",
		Side:      types.SideBuy,
		Price:     big.NewInt(price),
		Amount:    big.NewInt(amount),
		Trader:    "test-buyer",
		Nonce:     1,
		CreatedAt: time.Now(),
	}
}

// SampleSellOrder returns a sample sell order for testing.
func SampleSellOrder(id string, price, amount int64) *types.Order {
	return &types.Order{
		ID:        id,
		Pair:      "ETH/USDC",
		Side:      types.SideSell,
		Price:     big.NewInt(price),
		Amount:    big.NewInt(amount),
		Trader:    "test-seller",
		Nonce:     1,
		CreatedAt: time.Now(),
	}
}

// SampleMatchedOrder returns a sample matched order for testing.
func SampleMatchedOrder(id string) *types.MatchedOrder {
	return &types.MatchedOrder{
		ID:        id,
		BuyOrder:  *SampleBuyOrder("buy-1", 1000, 10),
		SellOrder: *SampleSellOrder("sell-1", 990, 10),
		Price:     big.NewInt(995),
		Amount:    big.NewInt(10),
		MatchedAt: time.Now(),
	}
}
