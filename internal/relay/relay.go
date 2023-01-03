package relay

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/peer"
	log "github.com/sirupsen/logrus"
	"golang.org/x/sync/errgroup"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/leader"
	"github.com/aryansoni/go-p2p-relayer/internal/matching"
	"github.com/aryansoni/go-p2p-relayer/internal/node"
	ps "github.com/aryansoni/go-p2p-relayer/internal/pubsub"
	"github.com/aryansoni/go-p2p-relayer/internal/settlement"
	"github.com/aryansoni/go-p2p-relayer/internal/store"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
	"github.com/aryansoni/go-p2p-relayer/internal/validator"
	"github.com/aryansoni/go-p2p-relayer/internal/worker"
)

// Relay is the top-level orchestrator that wires all services together.
type Relay struct {
	cfg         *config.Config
	host        host.Host
	broker      *ps.Broker
	leaderState *leader.State
	matchPool   *matching.Pool
	engine      *matching.Engine
	validatorSvc *validator.Service
	aggregator  *validator.Aggregator
	submitter   *settlement.Submitter
	workerPool  *worker.Pool
	channels    *Channels
	orders      *store.OrderRepository
	settlements *store.SettlementRepository
}

// New creates a fully wired Relay node.
func New(cfg *config.Config, h host.Host, orders *store.OrderRepository, settlements *store.SettlementRepository) (*Relay, error) {
	channels := NewChannels()

	leaderState := leader.NewState(h.ID())
	matchPool := matching.NewPool()
	engine := matching.NewEngine(matchPool, h.ID(), cfg.MatchingInterval, channels.MatchedOrders)
	workerPool := worker.NewPool(cfg.MaxConcurrentWorkers)

	privKey := h.Peerstore().PrivKey(h.ID())
	validatorSvc := validator.NewService(h.ID(), privKey, channels.OutgoingSignatures)

	thresholdFn := validator.DefaultThreshold(cfg.ThresholdNumerator, cfg.ThresholdDenominator)
	aggregator := validator.NewAggregator(thresholdFn, func() int {
		return len(h.Network().Peers()) + 1 // +1 for self
	})

	submitter := settlement.NewSubmitter(settlements)

	return &Relay{
		cfg:          cfg,
		host:         h,
		leaderState:  leaderState,
		matchPool:    matchPool,
		engine:       engine,
		validatorSvc: validatorSvc,
		aggregator:   aggregator,
		submitter:    submitter,
		workerPool:   workerPool,
		channels:     channels,
		orders:       orders,
		settlements:  settlements,
	}, nil
}

// Start initializes networking and runs the relay event loops.
func (r *Relay) Start(ctx context.Context) error {
	// Setup discovery
	if _, err := node.SetupDHT(ctx, r.host, r.cfg.BootstrapPeers); err != nil {
		log.WithError(err).Warn("DHT setup failed, continuing without DHT")
	}

	if r.cfg.EnableMDNS {
		if err := node.SetupMDNS(r.host); err != nil {
			log.WithError(err).Warn("MDNS setup failed")
		}
	}

	// Setup pubsub
	broker, err := ps.NewBroker(ctx, r.host)
	if err != nil {
		return fmt.Errorf("creating broker: %w", err)
	}
	r.broker = broker

	// Create dispatcher
	dispatcher := ps.NewDispatcher(
		r.host,
		r.handleIncomingOrder,
		r.handleIncomingMatchedOrder,
		r.handleIncomingSignature,
		nil,
	)

	// Subscribe to all topics
	for _, topic := range []string{ps.TopicOrders, ps.TopicMatched, ps.TopicSignatures, ps.TopicSettlement} {
		if err := broker.JoinAndSubscribe(ctx, topic, dispatcher.HandleMessage); err != nil {
			return fmt.Errorf("subscribing to %s: %w", topic, err)
		}
	}

	g, gCtx := errgroup.WithContext(ctx)

	// Epoch ticker for leader election
	g.Go(func() error {
		r.runEpochTicker(gCtx)
		return nil
	})

	// Leader matching engine
	g.Go(func() error {
		r.runLeaderLoop(gCtx)
		return nil
	})

	// Process matched orders from channel (broadcast by leader)
	g.Go(func() error {
		r.runMatchedOrderBroadcaster(gCtx)
		return nil
	})

	// Process outgoing signatures
	g.Go(func() error {
		r.runSignatureBroadcaster(gCtx)
		return nil
	})

	// Process settlement
	g.Go(func() error {
		r.runSettlementProcessor(gCtx)
		return nil
	})

	// Process incoming orders into the pool
	g.Go(func() error {
		r.runOrderProcessor(gCtx)
		return nil
	})

	log.WithField("peer_id", r.host.ID()).Info("relay node started")
	return g.Wait()
}

// Stop gracefully shuts down the relay.
func (r *Relay) Stop() {
	if r.broker != nil {
		r.broker.Close()
	}
	r.workerPool.Wait()
	if err := r.host.Close(); err != nil {
		log.WithError(err).Error("closing host")
	}
	log.Info("relay node stopped")
}

// Host returns the underlying libp2p host.
func (r *Relay) Host() host.Host {
	return r.host
}

func (r *Relay) handleIncomingOrder(ctx context.Context, order *types.Order) {
	select {
	case r.channels.IncomingOrders <- order:
	case <-ctx.Done():
	}
}

func (r *Relay) handleIncomingMatchedOrder(ctx context.Context, mo *types.MatchedOrder) {
	r.workerPool.Submit(func() {
		if err := r.validatorSvc.HandleMatchedOrder(ctx, mo); err != nil {
			log.WithError(err).WithField("match_id", mo.ID).Error("validating matched order")
		}
	})
}

func (r *Relay) handleIncomingSignature(ctx context.Context, sig *types.OrderSignature) {
	if !r.leaderState.IsLeader() {
		return
	}

	ready, sigs := r.aggregator.Add(*sig)
	if !ready {
		return
	}

	// Find the matched order - for now we store it when broadcasting
	select {
	case r.channels.SettlementReady <- &SettlementBundle{
		Match:      nil, // Will be looked up or stored separately
		Signatures: sigs,
	}:
	case <-ctx.Done():
	}
}

func (r *Relay) runEpochTicker(ctx context.Context) {
	ticker := time.NewTicker(r.cfg.EpochDuration)
	defer ticker.Stop()

	var epoch uint64

	// Run immediately once
	r.updateEpoch(epoch)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			epoch++
			r.updateEpoch(epoch)
		}
	}
}

func (r *Relay) updateEpoch(epoch uint64) {
	peers := r.host.Network().Peers()
	allPeers := append([]peer.ID{r.host.ID()}, peers...)
	r.leaderState.UpdateEpoch(allPeers, epoch)
}

func (r *Relay) runLeaderLoop(ctx context.Context) {
	// The matching engine runs continuously; it checks internally
	r.engine.Run(ctx)
}

func (r *Relay) runMatchedOrderBroadcaster(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case mo := <-r.channels.MatchedOrders:
			if !r.leaderState.IsLeader() {
				continue
			}

			payload, err := json.Marshal(mo)
			if err != nil {
				log.WithError(err).Error("marshaling matched order")
				continue
			}

			env := &types.Envelope{
				Type:      types.MsgTypeMatchedOrder,
				Sender:    r.host.ID().String(),
				Timestamp: time.Now().UnixNano(),
				Payload:   payload,
			}

			data, err := types.MarshalEnvelope(env)
			if err != nil {
				log.WithError(err).Error("marshaling envelope")
				continue
			}

			if err := r.broker.Publish(ctx, ps.TopicMatched, data); err != nil {
				log.WithError(err).Error("publishing matched order")
			}

			// Leader also validates its own matched order
			r.workerPool.Submit(func() {
				if err := r.validatorSvc.HandleMatchedOrder(ctx, mo); err != nil {
					log.WithError(err).Error("leader self-validating")
				}
			})
		}
	}
}

func (r *Relay) runSignatureBroadcaster(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case sig := <-r.channels.OutgoingSignatures:
			payload, err := json.Marshal(sig)
			if err != nil {
				log.WithError(err).Error("marshaling signature")
				continue
			}

			env := &types.Envelope{
				Type:      types.MsgTypeSignature,
				Sender:    r.host.ID().String(),
				Timestamp: time.Now().UnixNano(),
				Payload:   payload,
			}

			data, err := types.MarshalEnvelope(env)
			if err != nil {
				log.WithError(err).Error("marshaling envelope")
				continue
			}

			if err := r.broker.Publish(ctx, ps.TopicSignatures, data); err != nil {
				log.WithError(err).Error("publishing signature")
			}

			// If we're leader, also aggregate our own signature
			if r.leaderState.IsLeader() {
				ready, sigs := r.aggregator.Add(*sig)
				if ready {
					select {
					case r.channels.SettlementReady <- &SettlementBundle{Signatures: sigs}:
					case <-ctx.Done():
					}
				}
			}
		}
	}
}

func (r *Relay) runSettlementProcessor(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case bundle := <-r.channels.SettlementReady:
			if err := r.submitter.Submit(ctx, bundle.Match, bundle.Signatures); err != nil {
				log.WithError(err).Error("submitting settlement")
			}
		}
	}
}

func (r *Relay) runOrderProcessor(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case order := <-r.channels.IncomingOrders:
			r.matchPool.Add(order)

			if r.orders != nil {
				r.workerPool.Submit(func() {
					if err := r.orders.InsertIfNotExists(ctx, order); err != nil {
						log.WithError(err).WithField("order_id", order.ID).Error("persisting order")
					}
				})
			}

			log.WithFields(log.Fields{
				"order_id": order.ID,
				"pair":     order.Pair,
				"side":     order.Side,
				"pool_size": r.matchPool.Size(),
			}).Info("order added to pool")
		}
	}
}
