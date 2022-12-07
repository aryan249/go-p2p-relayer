package matching

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/google/uuid"
	"github.com/libp2p/go-libp2p/core/peer"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// Engine runs order matching on the leader node.
type Engine struct {
	pool     *Pool
	selfID   peer.ID
	interval time.Duration
	matchCh  chan<- *types.MatchedOrder
}

// NewEngine creates a matching engine.
func NewEngine(pool *Pool, selfID peer.ID, interval time.Duration, matchCh chan<- *types.MatchedOrder) *Engine {
	return &Engine{
		pool:     pool,
		selfID:   selfID,
		interval: interval,
		matchCh:  matchCh,
	}
}

// Run starts the periodic matching loop. Only call this on the leader.
func (e *Engine) Run(ctx context.Context) {
	ticker := time.NewTicker(e.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			matches := e.matchOrders()
			for _, m := range matches {
				m := m
				select {
				case e.matchCh <- m:
				case <-ctx.Done():
					return
				}
			}
		}
	}
}

// MatchOnce runs a single matching pass (useful for testing).
func (e *Engine) MatchOnce() []*types.MatchedOrder {
	return e.matchOrders()
}

func (e *Engine) matchOrders() []*types.MatchedOrder {
	buys, sells := e.pool.Snapshot()
	if len(buys) == 0 || len(sells) == 0 {
		return nil
	}

	var matches []*types.MatchedOrder
	usedBuys := make(map[string]bool)
	usedSells := make(map[string]bool)

	for _, buy := range buys {
		if usedBuys[buy.ID] {
			continue
		}
		for _, sell := range sells {
			if usedSells[sell.ID] {
				continue
			}
			if buy.Pair != sell.Pair {
				continue
			}
			// Buy price must be >= sell price for a match
			if buy.Price.Cmp(sell.Price) < 0 {
				continue
			}

			matchPrice := new(big.Int).Add(buy.Price, sell.Price)
			matchPrice.Div(matchPrice, big.NewInt(2))

			matchAmount := minBigInt(buy.Amount, sell.Amount)

			match := &types.MatchedOrder{
				ID:        fmt.Sprintf("match-%s", uuid.New().String()),
				BuyOrder:  *buy,
				SellOrder: *sell,
				Price:     matchPrice,
				Amount:    matchAmount,
				MatchedAt: time.Now(),
				MatchedBy: e.selfID,
			}

			matches = append(matches, match)
			usedBuys[buy.ID] = true
			usedSells[sell.ID] = true

			log.WithFields(log.Fields{
				"match_id": match.ID,
				"pair":     buy.Pair,
				"price":    matchPrice.String(),
				"amount":   matchAmount.String(),
			}).Info("orders matched")

			break
		}
	}

	// Remove matched orders from the pool
	for id := range usedBuys {
		e.pool.Remove(id)
	}
	for id := range usedSells {
		e.pool.Remove(id)
	}

	return matches
}

func minBigInt(a, b *big.Int) *big.Int {
	if a.Cmp(b) <= 0 {
		return new(big.Int).Set(a)
	}
	return new(big.Int).Set(b)
}
