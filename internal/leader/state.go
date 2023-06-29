package leader

import (
	"sync"
	"github.com/libp2p/go-libp2p/core/peer"
)

type State struct {
	mu           sync.RWMutex
	currentEpoch uint64
	leader       peer.ID
	self         peer.ID
}

func NewState(self peer.ID) *State {
	return &State{self: self}
}
