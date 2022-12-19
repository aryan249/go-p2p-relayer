package pubsub

import (
	"context"
	"encoding/json"

	ps "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// OrderHandler processes incoming orders.
type OrderHandler func(ctx context.Context, order *types.Order)

// MatchedOrderHandler processes incoming matched orders.
type MatchedOrderHandler func(ctx context.Context, mo *types.MatchedOrder)

// SignatureHandler processes incoming signatures.
type SignatureHandler func(ctx context.Context, sig *types.OrderSignature)

// SettlementHandler processes settlement confirmations.
type SettlementHandler func(ctx context.Context, sr *types.SettlementRecord)

// Dispatcher routes incoming pubsub messages to appropriate handlers.
type Dispatcher struct {
	selfID             string
	onOrder            OrderHandler
	onMatchedOrder     MatchedOrderHandler
	onSignature        SignatureHandler
	onSettlement       SettlementHandler
}

// NewDispatcher creates a message dispatcher.
func NewDispatcher(h host.Host, onOrder OrderHandler, onMatched MatchedOrderHandler, onSig SignatureHandler, onSettlement SettlementHandler) *Dispatcher {
	return &Dispatcher{
		selfID:         h.ID().String(),
		onOrder:        onOrder,
		onMatchedOrder: onMatched,
		onSignature:    onSig,
		onSettlement:   onSettlement,
	}
}

// HandleMessage is a MessageHandler that deserializes and dispatches messages.
func (d *Dispatcher) HandleMessage(ctx context.Context, msg *ps.Message) {
	if msg.ReceivedFrom.String() == d.selfID {
		return
	}

	env, err := types.UnmarshalEnvelope(msg.Data)
	if err != nil {
		log.WithError(err).Warn("failed to unmarshal envelope")
		return
	}

	switch env.Type {
	case types.MsgTypeOrder:
		var order types.Order
		if err := json.Unmarshal(env.Payload, &order); err != nil {
			log.WithError(err).Warn("failed to unmarshal order")
			return
		}
		if d.onOrder != nil {
			d.onOrder(ctx, &order)
		}

	case types.MsgTypeMatchedOrder:
		var mo types.MatchedOrder
		if err := json.Unmarshal(env.Payload, &mo); err != nil {
			log.WithError(err).Warn("failed to unmarshal matched order")
			return
		}
		if d.onMatchedOrder != nil {
			d.onMatchedOrder(ctx, &mo)
		}

	case types.MsgTypeSignature:
		var sig types.OrderSignature
		if err := json.Unmarshal(env.Payload, &sig); err != nil {
			log.WithError(err).Warn("failed to unmarshal signature")
			return
		}
		if d.onSignature != nil {
			d.onSignature(ctx, &sig)
		}

	case types.MsgTypeSettlement:
		var sr types.SettlementRecord
		if err := json.Unmarshal(env.Payload, &sr); err != nil {
			log.WithError(err).Warn("failed to unmarshal settlement")
			return
		}
		if d.onSettlement != nil {
			d.onSettlement(ctx, &sr)
		}

	default:
		log.WithField("type", env.Type).Warn("unknown message type")
	}
}
