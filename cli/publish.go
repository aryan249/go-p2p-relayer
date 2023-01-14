package cli

import (
	"context"
	"fmt"
	"time"
	"github.com/spf13/cobra"
)

var (
	orderPair   string
	orderSide   string
	orderPrice  string
	orderAmount string
	orderTrader string
)

var publishCmd = &cobra.Command{
	Use:   "publish-order",
	Short: "Publish a test order to the network",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = ctx
		fmt.Println("publish-order not yet implemented")
		return nil
	},
}

func init() {
	publishCmd.Flags().StringVar(&orderPair, "pair", "ETH/USDC", "trading pair")
	publishCmd.Flags().StringVar(&orderSide, "side", "buy", "order side")
	publishCmd.Flags().StringVar(&orderPrice, "price", "1000", "order price")
	publishCmd.Flags().StringVar(&orderAmount, "amount", "1", "order amount")
	publishCmd.Flags().StringVar(&orderTrader, "trader", "test-trader", "trader identifier")
}
