package pubsub

import (
	"context"
	"fmt"
	"sync"

	pubsub "github.com/libp2p/go-libp2p-pubsub"
	"github.com/libp2p/go-libp2p/core/host"
	log "github.com/sirupsen/logrus"
)

// MessageHandler processes incoming pubsub messages.
type MessageHandler func(ctx context.Context, msg *pubsub.Message)

// Broker wraps libp2p GossipSub and manages topic subscriptions.
type Broker struct {
	ps     *pubsub.PubSub
	mu     sync.RWMutex
	topics map[string]*pubsub.Topic
	subs   map[string]*pubsub.Subscription
	cancel map[string]context.CancelFunc
}

// NewBroker creates a GossipSub-backed message broker.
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

// JoinAndSubscribe joins a topic and starts reading messages in a goroutine.
func (b *Broker) JoinAndSubscribe(ctx context.Context, topicName string, handler MessageHandler) error {
	b.mu.Lock()
	defer b.mu.Unlock()

	if _, exists := b.topics[topicName]; exists {
		return fmt.Errorf("already subscribed to topic %s", topicName)
	}

	topic, err := b.ps.Join(topicName)
	if err != nil {
		return fmt.Errorf("joining topic %s: %w", topicName, err)
	}

	sub, err := topic.Subscribe()
	if err != nil {
		return fmt.Errorf("subscribing to topic %s: %w", topicName, err)
	}

	subCtx, cancel := context.WithCancel(ctx)
	b.topics[topicName] = topic
	b.subs[topicName] = sub
	b.cancel[topicName] = cancel

	go b.readLoop(subCtx, topicName, sub, handler)

	log.WithField("topic", topicName).Info("subscribed to topic")
	return nil
}

// Publish sends data to a topic.
func (b *Broker) Publish(ctx context.Context, topicName string, data []byte) error {
	b.mu.RLock()
	topic, ok := b.topics[topicName]
	b.mu.RUnlock()

	if !ok {
		return fmt.Errorf("not subscribed to topic %s", topicName)
	}

	return topic.Publish(ctx, data)
}

// Close shuts down all subscriptions.
func (b *Broker) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()

	for name, cancel := range b.cancel {
		cancel()
		if sub, ok := b.subs[name]; ok {
			sub.Cancel()
		}
		if topic, ok := b.topics[name]; ok {
			topic.Close()
		}
	}
}

func (b *Broker) readLoop(ctx context.Context, topicName string, sub *pubsub.Subscription, handler MessageHandler) {
	for {
		msg, err := sub.Next(ctx)
		if err != nil {
			if ctx.Err() != nil {
				return
			}
			log.WithError(err).WithField("topic", topicName).Error("reading from subscription")
			return
		}
		handler(ctx, msg)
	}
}
