package pubsub

import (
	"context"
	"testing"
	"time"

	ps "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBroker_JoinAndPublish(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	broker, err := NewBroker(ctx, h)
	require.NoError(t, err)
	defer broker.Close()

	received := make(chan []byte, 1)
	err = broker.JoinAndSubscribe(ctx, "/test/topic", func(_ context.Context, msg *ps.Message) {
		received <- msg.Data
	})
	require.NoError(t, err)

	time.Sleep(100 * time.Millisecond) // allow subscription to propagate

	err = broker.Publish(ctx, "/test/topic", []byte("hello"))
	require.NoError(t, err)

	select {
	case data := <-received:
		assert.Equal(t, []byte("hello"), data)
	case <-time.After(3 * time.Second):
		t.Fatal("timeout waiting for message")
	}
}

func TestBroker_DuplicateSubscription(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	broker, err := NewBroker(ctx, h)
	require.NoError(t, err)
	defer broker.Close()

	err = broker.JoinAndSubscribe(ctx, "/test/dup", func(_ context.Context, _ *ps.Message) {})
	require.NoError(t, err)

	err = broker.JoinAndSubscribe(ctx, "/test/dup", func(_ context.Context, _ *ps.Message) {})
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "already subscribed")
}

func TestBroker_PublishUnsubscribed(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	broker, err := NewBroker(ctx, h)
	require.NoError(t, err)
	defer broker.Close()

	err = broker.Publish(ctx, "/unknown/topic", []byte("data"))
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "not subscribed")
}
