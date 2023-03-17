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

func TestAggregator_DuplicateSigner(t *testing.T) {
	threshold := DefaultThreshold(2, 3)
	agg := NewAggregator(threshold, func() int { return 3 })

	sig := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig")}

	ready, _ := agg.Add(sig)
	assert.False(t, ready)

	// Same signer again
	ready, _ = agg.Add(sig)
	assert.False(t, ready)
}

func TestAggregator_DifferentMatches(t *testing.T) {
	threshold := DefaultThreshold(2, 3)
	agg := NewAggregator(threshold, func() int { return 3 })

	sig1 := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig1")}
	sig2 := types.OrderSignature{MatchID: "match-2", Signer: peer.ID("peer-1"), Signature: []byte("sig2")}

	ready, _ := agg.Add(sig1)
	assert.False(t, ready)

	ready, _ = agg.Add(sig2)
	assert.False(t, ready) // different match ID
}

func TestAggregator_GetSignatures(t *testing.T) {
	threshold := DefaultThreshold(2, 3)
	agg := NewAggregator(threshold, func() int { return 3 })

	sig := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig")}
	agg.Add(sig)

	sigs := agg.GetSignatures("match-1")
	assert.Len(t, sigs, 1)

	sigs = agg.GetSignatures("nonexistent")
	assert.Len(t, sigs, 0)
}

func TestAggregator_Cleanup(t *testing.T) {
	threshold := DefaultThreshold(2, 3)
	agg := NewAggregator(threshold, func() int { return 3 })

	sig := types.OrderSignature{MatchID: "match-1", Signer: peer.ID("peer-1"), Signature: []byte("sig")}
	agg.Add(sig)

	agg.Cleanup("match-1")
	sigs := agg.GetSignatures("match-1")
	assert.Len(t, sigs, 0)
}

func TestDefaultThreshold(t *testing.T) {
	threshold := DefaultThreshold(2, 3)

	assert.Equal(t, 2, threshold(3))  // 2/3 of 3 = 2
	assert.Equal(t, 3, threshold(4))  // 2/3 of 4 = 2.67 -> 3
	assert.Equal(t, 4, threshold(5))  // 2/3 of 5 = 3.33 -> 4
	assert.Equal(t, 4, threshold(6))  // 2/3 of 6 = 4
	assert.Equal(t, 1, threshold(1))  // 2/3 of 1 = 0.67 -> 1
}
