package types

import "github.com/libp2p/go-libp2p/core/peer"

type ValidatorInfo struct {
	PeerID peer.ID `json:"peer_id"`
	Weight uint64  `json:"weight"`
}

type OrderSignature struct {
	MatchID   string  `json:"match_id"`
	Signer    peer.ID `json:"signer"`
	Signature []byte  `json:"signature"`
}
