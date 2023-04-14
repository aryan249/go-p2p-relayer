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
