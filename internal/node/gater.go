package node

import (
	"sync"

	"github.com/libp2p/go-libp2p/core/control"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/multiformats/go-multiaddr"
)

// Gater implements connmgr.ConnectionGater with a deny list.
type Gater struct {
	mu      sync.RWMutex
	blocked map[peer.ID]struct{}
}

// NewGater creates a new connection gater.
func NewGater() *Gater {
	return &Gater{
		blocked: make(map[peer.ID]struct{}),
	}
}

// BlockPeer adds a peer to the deny list.
func (g *Gater) BlockPeer(id peer.ID) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.blocked[id] = struct{}{}
}

// UnblockPeer removes a peer from the deny list.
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

func (g *Gater) InterceptPeerDial(p peer.ID) bool {
	return !g.isBlocked(p)
}

func (g *Gater) InterceptAddrDial(p peer.ID, _ multiaddr.Multiaddr) bool {
	return !g.isBlocked(p)
}

func (g *Gater) InterceptAccept(addrs network.ConnMultiaddrs) bool {
	return true
}

func (g *Gater) InterceptSecured(dir network.Direction, p peer.ID, _ network.ConnMultiaddrs) bool {
	return !g.isBlocked(p)
}

func (g *Gater) InterceptUpgraded(conn network.Conn) (bool, control.DisconnectReason) {
	if g.isBlocked(conn.RemotePeer()) {
		return false, control.DisconnectReason(0)
	}
	return true, 0
}
