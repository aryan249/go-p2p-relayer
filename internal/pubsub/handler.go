package pubsub

import (
	"context"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type OrderHandler func(ctx context.Context, order *types.Order)
type MatchedOrderHandler func(ctx context.Context, mo *types.MatchedOrder)
type SignatureHandler func(ctx context.Context, sig *types.OrderSignature)
type SettlementHandler func(ctx context.Context, sr *types.SettlementRecord)

type Dispatcher struct {
	selfID             string
	onOrder            OrderHandler
	onMatchedOrder     MatchedOrderHandler
	onSignature        SignatureHandler
	onSettlement       SettlementHandler
}

func NewDispatcher(h host.Host, onOrder OrderHandler, onMatched MatchedOrderHandler, onSig SignatureHandler, onSettlement SettlementHandler) *Dispatcher {
	return &Dispatcher{
		selfID:         h.ID().String(),
		onOrder:        onOrder,
		onMatchedOrder: onMatched,
		onSignature:    onSig,
		onSettlement:   onSettlement,
	}
}
