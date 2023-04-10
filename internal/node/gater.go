package node

import (
	"sync"
	"github.com/libp2p/go-libp2p/core/peer"
)

type Gater struct {
	mu      sync.RWMutex
	blocked map[peer.ID]struct{}
}

func NewGater() *Gater {
	return &Gater{blocked: make(map[peer.ID]struct{})}
}

func (g *Gater) BlockPeer(id peer.ID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.blocked[id] = struct{}{}
}

func (g *Gater) UnblockPeer(id peer.ID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.blocked, id)
}

func (g *Gater) isBlocked(id peer.ID) bool {
	g.mu.RLock()
	defer g.mu.RUnlock()
	_, ok := g.blocked[id]
	return ok
}
