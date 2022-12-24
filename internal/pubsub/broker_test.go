package pubsub

import (
	"context"
	"testing"

	"github.com/libp2p/go-libp2p"
	"github.com/stretchr/testify/require"
)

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
	require.Error(t, err)
}
