package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	pubsub_lib "github.com/libp2p/go-libp2p-pubsub"
	"github.com/spf13/cobra"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/node"
	ps "github.com/aryansoni/go-p2p-relayer/internal/pubsub"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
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
	RunE:  runPublish,
}

func init() {
	publishCmd.Flags().StringVar(&orderPair, "pair", "ETH/USDC", "trading pair")
	publishCmd.Flags().StringVar(&orderSide, "side", "buy", "order side (buy/sell)")
	publishCmd.Flags().StringVar(&orderPrice, "price", "1000", "order price")
	publishCmd.Flags().StringVar(&orderAmount, "amount", "1", "order amount")
	publishCmd.Flags().StringVar(&orderTrader, "trader", "test-trader", "trader identifier")
}

func runPublish(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	h, err := node.NewHost(cfg, nil)
	if err != nil {
		return err
	}
	defer h.Close()

	// Connect to bootstrap peers
	if len(cfg.BootstrapPeers) > 0 {
		if _, err := node.SetupDHT(ctx, h, cfg.BootstrapPeers); err != nil {
			return fmt.Errorf("DHT setup: %w", err)
		}
	}

	if cfg.EnableMDNS {
		if err := node.SetupMDNS(h); err != nil {
			return fmt.Errorf("MDNS setup: %w", err)
		}
		time.Sleep(2 * time.Second) // allow discovery
	}

	broker, err := ps.NewBroker(ctx, h)
	if err != nil {
		return fmt.Errorf("creating broker: %w", err)
	}
	defer broker.Close()

	// Join topic (need to subscribe to publish)
	if err := broker.JoinAndSubscribe(ctx, ps.TopicOrders, func(_ context.Context, _ *pubsub_lib.Message) {}); err != nil {
		return fmt.Errorf("joining topic: %w", err)
	}

	time.Sleep(1 * time.Second) // allow mesh formation

	side := types.SideBuy
	if orderSide == "sell" {
		side = types.SideSell
	}

	price, ok := new(big.Int).SetString(orderPrice, 10)
	if !ok {
		return fmt.Errorf("invalid price: %s", orderPrice)
	}
	amount, ok := new(big.Int).SetString(orderAmount, 10)
	if !ok {
		return fmt.Errorf("invalid amount: %s", orderAmount)
	}

	order := &types.Order{
		ID:        fmt.Sprintf("order-%s", uuid.New().String()),
		Pair:      orderPair,
		Side:      side,
		Price:     price,
		Amount:    amount,
		Trader:    orderTrader,
		Nonce:     uint64(time.Now().UnixNano()),
		CreatedAt: time.Now(),
	}

	payload, err := json.Marshal(order)
	if err != nil {
		return fmt.Errorf("marshaling order: %w", err)
	}

	env := &types.Envelope{
		Type:      types.MsgTypeOrder,
		Sender:    h.ID().String(),
		Timestamp: time.Now().UnixNano(),
		Payload:   payload,
	}

	data, err := types.MarshalEnvelope(env)
	if err != nil {
		return fmt.Errorf("marshaling envelope: %w", err)
	}

	if err := broker.Publish(ctx, ps.TopicOrders, data); err != nil {
		return fmt.Errorf("publishing order: %w", err)
	}

	fmt.Printf("Order published: %s (%s %s @ %s x %s)\n", order.ID, order.Side, order.Pair, order.Price, order.Amount)
	return nil
}
