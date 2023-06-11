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
}
