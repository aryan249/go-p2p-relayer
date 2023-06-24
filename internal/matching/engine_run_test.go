package matching

import (
	"context"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
	"github.com/aryansoni/go-p2p-relayer/testutil"
)

func TestEngine_Run(t *testing.T) {
	pool := NewPool()
	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 100*time.Millisecond, ch)

	ctx, cancel := context.WithCancel(context.Background())

	// Add matching orders before starting
	pool.Add(testutil.SampleBuyOrder("buy-1", 1000, 10))
	pool.Add(testutil.SampleSellOrder("sell-1", 990, 10))

	go engine.Run(ctx)

	// Wait for a match
	select {
	case mo := <-ch:
		assert.NotEmpty(t, mo.ID)
		assert.Equal(t, "buy-1", mo.BuyOrder.ID)
		assert.Equal(t, "sell-1", mo.SellOrder.ID)
	case <-time.After(2 * time.Second):
		t.Fatal("timeout waiting for match")
	}

	cancel()
}

func TestEngine_Run_ContextCancel(t *testing.T) {
	pool := NewPool()
	ch := make(chan *types.MatchedOrder, 10)
	engine := NewEngine(pool, peer.ID("leader"), 50*time.Millisecond, ch)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		engine.Run(ctx)
		close(done)
	}()

	cancel()

	select {
	case <-done:
		// Run exited correctly
	case <-time.After(time.Second):
		t.Fatal("Run did not exit on context cancel")
	}
}
