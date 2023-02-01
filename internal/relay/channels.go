package relay

import "github.com/aryansoni/go-p2p-relayer/internal/types"

type SettlementBundle struct {
	Match      *types.MatchedOrder
	Signatures []types.OrderSignature
}
