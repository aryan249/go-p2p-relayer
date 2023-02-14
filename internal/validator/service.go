package validator

import (
	"fmt"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func verifyMatchedOrder(mo *types.MatchedOrder) error {
	if mo.ID == "" {
		return fmt.Errorf("match ID is empty")
	}
	if mo.BuyOrder.ID == "" || mo.SellOrder.ID == "" {
		return fmt.Errorf("order IDs are empty")
	}
	if mo.BuyOrder.Side != types.SideBuy {
		return fmt.Errorf("buy order has wrong side: %v", mo.BuyOrder.Side)
	}
	if mo.SellOrder.Side != types.SideSell {
		return fmt.Errorf("sell order has wrong side: %v", mo.SellOrder.Side)
	}
	if mo.BuyOrder.Pair != mo.SellOrder.Pair {
		return fmt.Errorf("pair mismatch: %s vs %s", mo.BuyOrder.Pair, mo.SellOrder.Pair)
	}
	if mo.BuyOrder.Price.Cmp(mo.SellOrder.Price) < 0 {
		return fmt.Errorf("buy price (%s) < sell price (%s)", mo.BuyOrder.Price, mo.SellOrder.Price)
	}
	if mo.Amount == nil || mo.Amount.Sign() <= 0 {
		return fmt.Errorf("match amount must be positive")
	}
	return nil
}
