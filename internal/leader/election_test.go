package leader

import (
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
)

func TestElectLeader_Empty(t *testing.T) {
	result := ElectLeader(nil, 0)
	assert.Equal(t, peer.ID(""), result)
}

func TestElectLeader_SinglePeer(t *testing.T) {
	peers := []peer.ID{"peer-1"}
	result := ElectLeader(peers, 0)
	assert.Equal(t, peer.ID("peer-1"), result)
}

func TestElectLeader_Deterministic(t *testing.T) {
	peers := []peer.ID{"peer-a", "peer-b", "peer-c"}

	result1 := ElectLeader(peers, 42)
	result2 := ElectLeader(peers, 42)
	assert.Equal(t, result1, result2)
}

func TestElectLeader_DifferentEpochs(t *testing.T) {
	peers := []peer.ID{"peer-a", "peer-b", "peer-c", "peer-d", "peer-e"}

	// With enough peers and different epochs, we should get different leaders sometimes
	leaders := make(map[peer.ID]bool)
	for epoch := uint64(0); epoch < 100; epoch++ {
		leader := ElectLeader(peers, epoch)
		leaders[leader] = true
	}
	// Should have more than one unique leader across 100 epochs
	assert.Greater(t, len(leaders), 1)
}

func TestElectLeader_OrderIndependent(t *testing.T) {
	peers1 := []peer.ID{"peer-c", "peer-a", "peer-b"}
	peers2 := []peer.ID{"peer-a", "peer-b", "peer-c"}

	result1 := ElectLeader(peers1, 10)
	result2 := ElectLeader(peers2, 10)
	assert.Equal(t, result1, result2, "leader should be the same regardless of input order")
}

func TestState_IsLeader(t *testing.T) {
	self := peer.ID("peer-a")
	state := NewState(self)

	peers := []peer.ID{"peer-a", "peer-b", "peer-c"}

	// Find an epoch where self is leader
	var foundLeaderEpoch bool
	for epoch := uint64(0); epoch < 100; epoch++ {
		state.UpdateEpoch(peers, epoch)
		if state.IsLeader() {
			foundLeaderEpoch = true
			assert.Equal(t, self, state.Leader())
			break
		}
	}
	assert.True(t, foundLeaderEpoch, "self should be leader in at least one of 100 epochs")
}

func TestState_Epoch(t *testing.T) {
	state := NewState("peer-a")
	peers := []peer.ID{"peer-a", "peer-b"}

	state.UpdateEpoch(peers, 5)
	assert.Equal(t, uint64(5), state.Epoch())
}

func TestState_Self(t *testing.T) {
	state := NewState("peer-a")
	assert.Equal(t, peer.ID("peer-a"), state.Self())
}
