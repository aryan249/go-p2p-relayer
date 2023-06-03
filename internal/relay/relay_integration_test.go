package relay

import (
	"context"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	pubsub_lib "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	ps "github.com/aryansoni/go-p2p-relayer/internal/pubsub"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func TestRelay_MatchedOrderBroadcaster(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup broker
	broker, err := ps.NewBroker(ctx, h)
	require.NoError(t, err)
	r.broker = broker

	received := make(chan []byte, 1)
	err = broker.JoinAndSubscribe(ctx, ps.TopicMatched, func(_ context.Context, _ *pubsub_lib.Message) {})
	require.NoError(t, err)
	_ = received

	// Make self the leader
	r.leaderState.UpdateEpoch([]peer.ID{h.ID()}, 0)
	assert.True(t, r.leaderState.IsLeader())

	go r.runMatchedOrderBroadcaster(ctx)

	mo := &types.MatchedOrder{
		ID: "match-test",
		BuyOrder: types.Order{
			ID: "buy-1", Pair: "ETH/USDC", Side: types.SideBuy,
			Price: big.NewInt(1000), Amount: big.NewInt(10),
		},
		SellOrder: types.Order{
			ID: "sell-1", Pair: "ETH/USDC", Side: types.SideSell,
			Price: big.NewInt(990), Amount: big.NewInt(10),
		},
		Price:  big.NewInt(995),
		Amount: big.NewInt(10),
	}

	r.channels.MatchedOrders <- mo
	time.Sleep(200 * time.Millisecond) // let it process
}

func TestRelay_SignatureBroadcaster(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	broker, err := ps.NewBroker(ctx, h)
	require.NoError(t, err)
	r.broker = broker

	err = broker.JoinAndSubscribe(ctx, ps.TopicSignatures, func(_ context.Context, _ *pubsub_lib.Message) {})
	require.NoError(t, err)

	go r.runSignatureBroadcaster(ctx)

	sig := &types.OrderSignature{
		MatchID:   "match-1",
		Signer:    h.ID(),
		Signature: []byte("test-sig"),
	}

	r.channels.OutgoingSignatures <- sig
	time.Sleep(200 * time.Millisecond)
}

func TestRelay_SettlementProcessor(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go r.runSettlementProcessor(ctx)

	bundle := &SettlementBundle{
		Match: nil,
		Signatures: []types.OrderSignature{
			{MatchID: "match-1", Signer: h.ID(), Signature: []byte("sig")},
		},
	}

	r.channels.SettlementReady <- bundle
	time.Sleep(200 * time.Millisecond)
}

func TestRelay_HandleIncomingSignature_NotLeader(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	// Not leader (default state)
	sig := &types.OrderSignature{
		MatchID:   "match-1",
		Signer:    h.ID(),
		Signature: []byte("sig"),
	}

	// Should not panic or block
	r.handleIncomingSignature(context.Background(), sig)
}

func TestRelay_HandleIncomingMatchedOrder(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	mo := &types.MatchedOrder{
		ID: "match-1",
		BuyOrder: types.Order{
			ID: "buy-1", Pair: "ETH/USDC", Side: types.SideBuy,
			Price: big.NewInt(1000), Amount: big.NewInt(10),
		},
		SellOrder: types.Order{
			ID: "sell-1", Pair: "ETH/USDC", Side: types.SideSell,
			Price: big.NewInt(990), Amount: big.NewInt(10),
		},
		Price:  big.NewInt(995),
		Amount: big.NewInt(10),
	}

	// Should submit to worker pool without blocking
	r.handleIncomingMatchedOrder(ctx, mo)
	r.workerPool.Wait()
}

func TestRelay_EpochTicker(t *testing.T) {
	cfg := &config.Config{
		ListenAddrs:          []string{"/ip4/127.0.0.1/tcp/0"},
		EnableMDNS:           false,
		MatchingInterval:     100 * time.Millisecond,
		ThresholdNumerator:   2,
		ThresholdDenominator: 3,
		MaxConcurrentWorkers: 10,
		EpochDuration:        200 * time.Millisecond,
	}

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
	defer cancel()

	go r.runEpochTicker(ctx)

	time.Sleep(450 * time.Millisecond)
	assert.Greater(t, r.leaderState.Epoch(), uint64(0))
}

func TestEnvelope_RoundTrip(t *testing.T) {
	order := &types.Order{
		ID:   "order-1",
		Pair: "ETH/USDC",
		Side: types.SideBuy,
		Price: big.NewInt(1000),
		Amount: big.NewInt(10),
	}

	payload, err := json.Marshal(order)
	require.NoError(t, err)

	env := &types.Envelope{
		Type:      types.MsgTypeOrder,
		Sender:    "test-sender",
		Timestamp: time.Now().UnixNano(),
		Payload:   payload,
	}

	data, err := types.MarshalEnvelope(env)
	require.NoError(t, err)

	decoded, err := types.UnmarshalEnvelope(data)
	require.NoError(t, err)

	var decodedOrder types.Order
	require.NoError(t, json.Unmarshal(decoded.Payload, &decodedOrder))
	assert.Equal(t, "order-1", decodedOrder.ID)
}
