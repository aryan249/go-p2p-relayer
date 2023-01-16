package pubsub

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	ps "github.com/libp2p/go-libp2p-pubsub"
	pb "github.com/libp2p/go-libp2p-pubsub/pb"
	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

func TestDispatcher_HandleOrderMessage(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	received := make(chan *types.Order, 1)
	d := NewDispatcher(h,
		func(_ context.Context, o *types.Order) { received <- o },
		nil, nil, nil,
	)

	order := &types.Order{
		ID:   "order-1",
		Pair: "ETH/USDC",
		Side: types.SideBuy,
		Price: big.NewInt(1000),
		Amount: big.NewInt(10),
	}

	payload, _ := json.Marshal(order)
	env := &types.Envelope{
		Type:    types.MsgTypeOrder,
		Sender:  "other-peer",
		Payload: payload,
	}
	data, _ := types.MarshalEnvelope(env)

	otherPeer := peer.ID("other-peer")
	msg := &ps.Message{
		Message: &pb.Message{
			Data: data,
		},
		ReceivedFrom: otherPeer,
	}

	d.HandleMessage(context.Background(), msg)

	select {
	case o := <-received:
		assert.Equal(t, "order-1", o.ID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestDispatcher_SkipSelfMessages(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	received := make(chan *types.Order, 1)
	d := NewDispatcher(h,
		func(_ context.Context, o *types.Order) { received <- o },
		nil, nil, nil,
	)

	msg := &ps.Message{
		Message:      &pb.Message{Data: []byte("anything")},
		ReceivedFrom: h.ID(), // from self
	}

	d.HandleMessage(context.Background(), msg)

	select {
	case <-received:
		t.Fatal("should not receive own message")
	case <-time.After(100 * time.Millisecond):
		// expected
	}
}

func TestDispatcher_InvalidEnvelope(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	d := NewDispatcher(h, nil, nil, nil, nil)

	msg := &ps.Message{
		Message:      &pb.Message{Data: []byte("not json")},
		ReceivedFrom: peer.ID("other"),
	}

	// Should not panic
	d.HandleMessage(context.Background(), msg)
}

func genPeerID(t *testing.T) peer.ID {
	t.Helper()
	privKey, _, err := crypto.GenerateEd25519Key(rand.Reader)
	require.NoError(t, err)
	pid, err := peer.IDFromPrivateKey(privKey)
	require.NoError(t, err)
	return pid
}

func TestDispatcher_HandleSignatureMessage(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	signerID := genPeerID(t)

	received := make(chan *types.OrderSignature, 1)
	d := NewDispatcher(h, nil, nil,
		func(_ context.Context, sig *types.OrderSignature) { received <- sig },
		nil,
	)

	sig := &types.OrderSignature{
		MatchID:   "match-1",
		Signer:    signerID,
		Signature: []byte("sig"),
	}

	payload, _ := json.Marshal(sig)
	env := &types.Envelope{
		Type:    types.MsgTypeSignature,
		Payload: payload,
	}
	data, _ := types.MarshalEnvelope(env)

	msg := &ps.Message{
		Message:      &pb.Message{Data: data},
		ReceivedFrom: peer.ID("other"),
	}

	d.HandleMessage(context.Background(), msg)

	select {
	case s := <-received:
		assert.Equal(t, "match-1", s.MatchID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestDispatcher_HandleMatchedOrderMessage(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	received := make(chan *types.MatchedOrder, 1)
	d := NewDispatcher(h, nil,
		func(_ context.Context, mo *types.MatchedOrder) { received <- mo },
		nil, nil,
	)

	leaderID := genPeerID(t)
	mo := &types.MatchedOrder{
		ID: "match-1",
		BuyOrder: types.Order{ID: "buy-1", Pair: "ETH/USDC", Side: types.SideBuy,
			Price: big.NewInt(1000), Amount: big.NewInt(10)},
		SellOrder: types.Order{ID: "sell-1", Pair: "ETH/USDC", Side: types.SideSell,
			Price: big.NewInt(990), Amount: big.NewInt(10)},
		Price:     big.NewInt(995),
		Amount:    big.NewInt(10),
		MatchedBy: leaderID,
	}

	payload, _ := json.Marshal(mo)
	env := &types.Envelope{
		Type:    types.MsgTypeMatchedOrder,
		Payload: payload,
	}
	data, _ := types.MarshalEnvelope(env)

	msg := &ps.Message{
		Message:      &pb.Message{Data: data},
		ReceivedFrom: peer.ID("other"),
	}

	d.HandleMessage(context.Background(), msg)

	select {
	case m := <-received:
		assert.Equal(t, "match-1", m.ID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestDispatcher_HandleSettlementMessage(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	received := make(chan *types.SettlementRecord, 1)
	d := NewDispatcher(h, nil, nil, nil,
		func(_ context.Context, sr *types.SettlementRecord) { received <- sr },
	)

	sr := &types.SettlementRecord{
		ID:      "settlement-1",
		MatchID: "match-1",
	}

	payload, _ := json.Marshal(sr)
	env := &types.Envelope{
		Type:    types.MsgTypeSettlement,
		Payload: payload,
	}
	data, _ := types.MarshalEnvelope(env)

	msg := &ps.Message{
		Message:      &pb.Message{Data: data},
		ReceivedFrom: peer.ID("other"),
	}

	d.HandleMessage(context.Background(), msg)

	select {
	case s := <-received:
		assert.Equal(t, "settlement-1", s.ID)
	case <-time.After(time.Second):
		t.Fatal("timeout")
	}
}

func TestDispatcher_UnknownMessageType(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	d := NewDispatcher(h, nil, nil, nil, nil)

	env := &types.Envelope{
		Type:    types.MessageType(99),
		Payload: json.RawMessage(`{}`),
	}
	data, _ := types.MarshalEnvelope(env)

	msg := &ps.Message{
		Message:      &pb.Message{Data: data},
		ReceivedFrom: peer.ID("other"),
	}

	// Should not panic
	d.HandleMessage(context.Background(), msg)
}
