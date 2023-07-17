package matching

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/aryansoni/go-p2p-relayer/testutil"
)

func TestPool_AddBuyOrder(t *testing.T) {
	pool := NewPool()
	order := testutil.SampleBuyOrder("buy-1", 1000, 10)

	pool.Add(order)
	assert.Equal(t, 1, pool.Size())

	buys, sells := pool.Snapshot()
	assert.Len(t, buys, 1)
	assert.Len(t, sells, 0)
	assert.Equal(t, "buy-1", buys[0].ID)
}

func TestPool_AddSellOrder(t *testing.T) {
	pool := NewPool()
	order := testutil.SampleSellOrder("sell-1", 990, 10)

	pool.Add(order)
	assert.Equal(t, 1, pool.Size())

	buys, sells := pool.Snapshot()
	assert.Len(t, buys, 0)
	assert.Len(t, sells, 1)
}

func TestPool_BuySortOrder(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("low", 900, 10))
	pool.Add(testutil.SampleBuyOrder("high", 1100, 10))
	pool.Add(testutil.SampleBuyOrder("mid", 1000, 10))

	buys, _ := pool.Snapshot()
	assert.Equal(t, "high", buys[0].ID) // highest price first
	assert.Equal(t, "mid", buys[1].ID)
	assert.Equal(t, "low", buys[2].ID)
}

func TestPool_SellSortOrder(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleSellOrder("high", 1100, 10))
	pool.Add(testutil.SampleSellOrder("low", 900, 10))
	pool.Add(testutil.SampleSellOrder("mid", 1000, 10))

	_, sells := pool.Snapshot()
	assert.Equal(t, "low", sells[0].ID) // lowest price first
	assert.Equal(t, "mid", sells[1].ID)
	assert.Equal(t, "high", sells[2].ID)
}

func TestPool_Remove(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))
	pool.Add(testutil.SampleSellOrder("sell-1", 990, 10))
	assert.Equal(t, 2, pool.Size())

	pool.Remove("buy-1")
	assert.Equal(t, 1, pool.Size())

	pool.Remove("sell-1")
	assert.Equal(t, 0, pool.Size())
}

func TestPool_RemoveNonexistent(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))

	pool.Remove("nonexistent")
	assert.Equal(t, 1, pool.Size())
}

func TestPool_SnapshotIsCopy(t *testing.T) {
	pool := NewPool()
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))

	buys, _ := pool.Snapshot()
	buys[0] = nil // modifying snapshot shouldn't affect pool

	newBuys, _ := pool.Snapshot()
	assert.NotNil(t, newBuys[0])
}
