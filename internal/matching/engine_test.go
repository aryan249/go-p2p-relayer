package matching

import (
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestEngine_MatchOnce_PriceCross(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))
	pool.Add(testutil.SampleSellOrder("sell-1", 990, 10))

	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)

	matches := engine.MatchOnce()
	require.Len(t, matches, 1)
	assert.Equal(t, "buy-1", matches[0].BuyOrder.ID)
	assert.Equal(t, "sell-1", matches[0].SellOrder.ID)
	assert.Equal(t, int64(995), matches[0].Price.Int64()) // avg of 1000 and 990
	assert.Equal(t, int64(10), matches[0].Amount.Int64())
	assert.Equal(t, peer.ID("leader"), matches[0].MatchedBy)

	// Orders should be removed from pool
	assert.Equal(t, 0, pool.Size())
}

func TestEngine_MatchOnce_NoCross(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 900, 10))
	pool.Add(testutil.SampleSellOrder("sell-1", 1000, 10))

	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)

	matches := engine.MatchOnce()
	assert.Nil(t, matches)
	assert.Equal(t, 2, pool.Size()) // orders remain
}

func TestEngine_MatchOnce_DifferentPairs(t *testing.T) {
	pool := NewPool()
	buy := testutil.SampleBuyOrder("buy-1", 1000, 10)
	sell := testutil.SampleSellOrder("sell-1", 990, 10)
	sell.Pair = "BTC/USDC"

	pool.Add(buy)
	pool.Add(sell)

	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)

	matches := engine.MatchOnce()
	assert.Nil(t, matches)
}

func TestEngine_MatchOnce_MinAmount(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 5))
	pool.Add(testutil.SampleSellOrder("sell-1", 990, 10))

	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)

	matches := engine.MatchOnce()
	require.Len(t, matches, 1)
	assert.Equal(t, int64(5), matches[0].Amount.Int64()) // min of 5, 10
}

func TestEngine_MatchOnce_MultipleMatches(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))
	pool.Add(testutil.SampleBuyOrder("buy-2", 990, 10))
	pool.Add(testutil.SampleSellOrder("sell-1", 980, 10))
	pool.Add(testutil.SampleSellOrder("sell-2", 985, 10))

	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 0, ch)

	matches := engine.MatchOnce()
	assert.Len(t, matches, 2)
	assert.Equal(t, 0, pool.Size())
}
