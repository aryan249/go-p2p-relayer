package matching

import (
	"testing"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
	"github.com/aryansoni/go-p2p-relayer/testutil"
)

func TestEngine_MatchOnce_NoOrders(t *testing.T) {
	pool := NewPool()
	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)
	matches := engine.MatchOnce()
	assert.Nil(t, matches)
}

func TestEngine_MatchOnce_BuyOnly(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))
	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)
	matches := engine.MatchOnce()
	assert.Nil(t, matches)
}
