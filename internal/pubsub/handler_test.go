package pubsub

import (
	"context"
	"encoding/json"
	"math/big"
	"testing"
	"time"

	ps "github.com/libp2p/go-libp2p-pubsub"
	pb "github.com/libp2p/go-libp2p-pubsub/pb"
	"github.com/libp2p/go-libp2p"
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

	order := &types.Order{ID: "order-1", Pair: "ETH/USDC", Side: types.SideBuy, Price: big.NewInt(1000), Amount: big.NewInt(10)}
	payload, _ := json.Marshal(order)
	env := &types.Envelope{Type: types.MsgTypeOrder, Sender: "other-peer", Payload: payload}
	data, _ := types.MarshalEnvelope(env)

	msg := &ps.Message{Message: &pb.Message{Data: data}, ReceivedFrom: peer.ID("other-peer")}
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

	msg := &ps.Message{Message: &pb.Message{Data: []byte("anything")}, ReceivedFrom: h.ID()}
	d.HandleMessage(context.Background(), msg)

	select {
	case <-received:
		t.Fatal("should not receive own message")
	case <-time.After(100 * time.Millisecond):
	}
}
