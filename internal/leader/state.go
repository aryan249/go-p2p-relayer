package leader

import (
	"sync"

	"github.com/libp2p/go-libp2p/core/peer"
	log "github.com/sirupsen/logrus"
)

// State tracks the current leader and epoch.
type State struct {
	mu           sync.RWMutex
	currentEpoch uint64
	leader       peer.ID
	self         peer.ID
}

// NewState creates a new leader state tracker.
func NewState(self peer.ID) *State {
	return &State{self: self}
}

// UpdateEpoch recalculates the leader for a new epoch.
func (s *State) UpdateEpoch(peers []peer.ID, epoch uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.currentEpoch = epoch
	s.leader = ElectLeader(peers, epoch)

	log.WithFields(log.Fields{
		"epoch":     epoch,
		"leader":    s.leader,
		"is_leader": s.leader == s.self,
		"peers":     len(peers),
	}).Info("epoch updated")
}

// IsLeader returns true if this node is the current leader.
func (s *State) IsLeader() bool {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.leader == s.self
}

// Leader returns the current leader's peer ID.
func (s *State) Leader() peer.ID {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.leader
}

// Epoch returns the current epoch number.
func (s *State) Epoch() uint64 {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.currentEpoch
}

// Self returns this node's peer ID.
func (s *State) Self() peer.ID {
	return s.self
}
