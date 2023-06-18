package relay

import "github.com/aryansoni/go-p2p-relayer/internal/types"

// SettlementBundle groups a matched order with its collected signatures.
type SettlementBundle struct {
	Match      *types.MatchedOrder
	Signatures []types.OrderSignature
}

// Channels holds the internal message-passing channels between services.
type Channels struct {
	IncomingOrders     chan *types.Order
	MatchedOrders      chan *types.MatchedOrder
	OutgoingSignatures chan *types.OrderSignature
	SettlementReady    chan *SettlementBundle
}

// NewChannels creates buffered channels for inter-service communication.
func NewChannels() *Channels {
	return &Channels{
		IncomingOrders:     make(chan *types.Order, 256),
		MatchedOrders:      make(chan *types.MatchedOrder, 64),
		OutgoingSignatures: make(chan *types.OrderSignature, 128),
		SettlementReady:    make(chan *SettlementBundle, 32),
	}
}
// verified
