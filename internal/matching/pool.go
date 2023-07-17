package matching

import (
	"sort"
	"sync"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type Pool struct {
	mu    sync.RWMutex
	buys  []*types.Order
	sells []*types.Order
}

func NewPool() *Pool {
	return &Pool{}
}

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
			return cmp > 0
		})
	case types.SideSell:
		p.sells = append(p.sells, order)
		sort.Slice(p.sells, func(i, j int) bool {
			cmp := p.sells[i].Price.Cmp(p.sells[j].Price)
			if cmp == 0 {
				return p.sells[i].CreatedAt.Before(p.sells[j].CreatedAt)
			}
			return cmp < 0
		})
	}
}
