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
	return nil
}
