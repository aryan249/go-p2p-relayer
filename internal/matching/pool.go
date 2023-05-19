package matching

import (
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
