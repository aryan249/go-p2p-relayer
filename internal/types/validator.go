package types

import "github.com/libp2p/go-libp2p/core/peer"

// ValidatorInfo describes a validator in the network.
type ValidatorInfo struct {
	PeerID peer.ID `json:"peer_id"`
	Weight uint64  `json:"weight"`
}

// OrderSignature is a validator's signature on a matched order.
type OrderSignature struct {
	MatchID   string  `json:"match_id"`
	Signer    peer.ID `json:"signer"`
	Signature []byte  `json:"signature"`
}

// SettlementRecord is persisted when a matched order reaches threshold.
type SettlementRecord struct {
	ID         string           `json:"id"`
	MatchID    string           `json:"match_id"`
	BuyOrderID string           `json:"buy_order_id"`
	SellOrderID string          `json:"sell_order_id"`
	Signatures []OrderSignature `json:"signatures"`
}
