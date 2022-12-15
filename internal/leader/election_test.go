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
