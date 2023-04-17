package matching

import (
	"time"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type Engine struct {
	pool     *Pool
	selfID   peer.ID
	interval time.Duration
	matchCh  chan<- *types.MatchedOrder
}

func NewEngine(pool *Pool, selfID peer.ID, interval time.Duration, matchCh chan<- *types.MatchedOrder) *Engine {
	return &Engine{
		pool:     pool,
		selfID:   selfID,
		interval: interval,
		matchCh:  matchCh,
	}
}
