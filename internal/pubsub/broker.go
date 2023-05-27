package pubsub

import (
	"context"
	"fmt"
	"sync"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
)

type MessageHandler func(ctx context.Context, msg *pubsub.Message)

type Broker struct {
	ps     *pubsub.PubSub
	mu     sync.RWMutex
	topics map[string]*pubsub.Topic
	subs   map[string]*pubsub.Subscription
	cancel map[string]context.CancelFunc
}

func NewBroker(ctx context.Context, h host.Host) (*Broker, error) {
	ps, err := pubsub.NewGossipSub(ctx, h)
	if err != nil {
		return nil, fmt.Errorf("creating gossipsub: %w", err)
	}
	return &Broker{
		ps:     ps,
		topics: make(map[string]*pubsub.Topic),
		subs:   make(map[string]*pubsub.Subscription),
		cancel: make(map[string]context.CancelFunc),
	}, nil
}
