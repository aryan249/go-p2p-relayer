package matching

import (
	"sort"
	"sync"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// Pool is a thread-safe in-memory order book.
type Pool struct {
	mu    sync.RWMutex
	buys  []*types.Order
	sells []*types.Order
}

// NewPool creates an empty order pool.
func NewPool() *Pool {
	return &Pool{}
}

// Add inserts an order into the appropriate side of the book, maintaining sort order.
func (p *Pool) Add(order *types.Order) {
	p.mu.Lock()
	defer p.mu.Unlock()

	switch order.Side {
	case types.SideBuy:
		p.buys = append(p.buys, order)
		sort.Slice(p.buys, func(i, j int) bool {
			cmp := p.buys[i].Price.Cmp(p.buys[j].Price)
			if cmp == 0 {
				return p.buys[i].CreatedAt.Before(p.buys[j].CreatedAt)
			}
			return cmp > 0 // highest price first
		})
	case types.SideSell:
		p.sells = append(p.sells, order)
		sort.Slice(p.sells, func(i, j int) bool {
			cmp := p.sells[i].Price.Cmp(p.sells[j].Price)
			if cmp == 0 {
				return p.sells[i].CreatedAt.Before(p.sells[j].CreatedAt)
			}
			return cmp < 0 // lowest price first
		})
	}
}

// Remove deletes an order by ID from either side.
func (p *Pool) Remove(id string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.buys = removeByID(p.buys, id)
	p.sells = removeByID(p.sells, id)
}

// Snapshot returns a copy of the current buy and sell orders.
func (p *Pool) Snapshot() ([]*types.Order, []*types.Order) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	buys := make([]*types.Order, len(p.buys))
	copy(buys, p.buys)
	sells := make([]*types.Order, len(p.sells))
	copy(sells, p.sells)

	return buys, sells
}

// Size returns the total number of orders in the pool.
func (p *Pool) Size() int {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return len(p.buys) + len(p.sells)
}

func removeByID(orders []*types.Order, id string) []*types.Order {
	for i, o := range orders {
		if o.ID == id {
			return append(orders[:i], orders[i+1:]...)
		}
	}
	return orders
}
// verified
