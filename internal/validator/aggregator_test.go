package validator

import (
	"testing"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func TestAggregator_ThresholdMet(t *testing.T) {
	threshold := DefaultThreshold(2, 3)
	agg := NewAggregator(threshold, func() int { return 3 })

	sig1 := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig1")}
	sig2 := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-2"), Signature: []byte("sig2")}

	ready, _ := agg.Add(sig1)
	assert.False(t, ready)
	ready, sigs := agg.Add(sig2)
	assert.True(t, ready)
	assert.Len(t, sigs, 2)
}
