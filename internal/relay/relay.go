package relay

import (
	"github.com/libp2p/go-libp2p/core/host"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/leader"
	"github.com/aryansoni/go-p2p-relayer/internal/matching"
	ps "github.com/aryansoni/go-p2p-relayer/internal/pubsub"
	"github.com/aryansoni/go-p2p-relayer/internal/settlement"
	"github.com/aryansoni/go-p2p-relayer/internal/store"
	"github.com/aryansoni/go-p2p-relayer/internal/validator"
	"github.com/aryansoni/go-p2p-relayer/internal/worker"
)

type Relay struct {
	cfg          *config.Config
	host         host.Host
	broker       *ps.Broker
	leaderState  *leader.State
	matchPool    *matching.Pool
	engine       *matching.Engine
	validatorSvc *validator.Service
	aggregator   *validator.Aggregator
	submitter    *settlement.Submitter
	workerPool   *worker.Pool
	channels     *Channels
	orders       *store.OrderRepository
	settlements  *store.SettlementRepository
}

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
		return len(h.Network().Peers()) + 1
	})

	submitter := settlement.NewSubmitter(settlements)

	return &Relay{
		cfg: cfg, host: h, leaderState: leaderState,
		matchPool: matchPool, engine: engine, validatorSvc: validatorSvc,
		aggregator: aggregator, submitter: submitter, workerPool: workerPool,
		channels: channels, orders: orders, settlements: settlements,
	}, nil
}

func (r *Relay) Host() host.Host {
	return r.host
}
