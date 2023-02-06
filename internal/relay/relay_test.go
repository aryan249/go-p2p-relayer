package relay

import (
	"context"
	"math/big"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func testConfig() *config.Config {
	return &config.Config{
		ListenAddrs:          []string{"/ip4/127.0.0.1/tcp/0"},
		EnableMDNS:           false,
		MatchingInterval:     100 * time.Millisecond,
		ThresholdNumerator:   2,
		ThresholdDenominator: 3,
		MaxConcurrentWorkers: 10,
		EpochDuration:        1 * time.Second,
	}
}

func TestNew(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, h.ID(), r.Host().ID())
}

func TestChannels(t *testing.T) {
	ch := NewChannels()
	assert.NotNil(t, ch.IncomingOrders)
	assert.NotNil(t, ch.MatchedOrders)
	assert.NotNil(t, ch.OutgoingSignatures)
	assert.NotNil(t, ch.SettlementReady)
}

func TestRelay_OrderProcessor(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go r.runOrderProcessor(ctx)

	order := &types.Order{
		ID:        "test-order-1",
		Pair:      "ETH/USDC",
		Side:      types.SideBuy,
		Price:     big.NewInt(1000),
		Amount:    big.NewInt(10),
		Trader:    "trader-1",
		CreatedAt: time.Now(),
	}

	r.channels.IncomingOrders <- order
	time.Sleep(50 * time.Millisecond)
	assert.Equal(t, 1, r.matchPool.Size())
}

func TestRelay_StartStop(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	errCh := make(chan error, 1)
	go func() {
		errCh <- r.Start(ctx)
	}()

	// Let it run briefly
	time.Sleep(500 * time.Millisecond)
	cancel()

	err = <-errCh
	// Should exit cleanly on context cancel
	if err != nil {
		assert.ErrorIs(t, err, context.Canceled)
	}

	r.Stop()
}

func TestRelay_HandleIncomingOrder(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx := context.Background()
	order := &types.Order{
		ID:   "order-1",
		Pair: "ETH/USDC",
		Side: types.SideBuy,
	}

	r.handleIncomingOrder(ctx, order)

	select {
	case received := <-r.channels.IncomingOrders:
		assert.Equal(t, "order-1", received.ID)
	case <-time.After(time.Second):
		t.Fatal("timeout waiting for order on channel")
	}
}

func TestRelay_UpdateEpoch(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	r.updateEpoch(0)
	assert.Equal(t, uint64(0), r.leaderState.Epoch())
	// With only self in the network, self should always be leader
	assert.True(t, r.leaderState.IsLeader())
}
