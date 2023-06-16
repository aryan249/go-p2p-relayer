package node

import (
	"testing"

	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
)

func TestGater_BlockUnblock(t *testing.T) {
	g := NewGater()
	peerID := peer.ID("test-peer-1")

	assert.True(t, g.InterceptPeerDial(peerID))

	g.BlockPeer(peerID)
	assert.False(t, g.InterceptPeerDial(peerID))
	assert.False(t, g.InterceptAddrDial(peerID, nil))

	g.UnblockPeer(peerID)
	assert.True(t, g.InterceptPeerDial(peerID))
}

func TestGater_AcceptAll(t *testing.T) {
	g := NewGater()
	assert.True(t, g.InterceptAccept(nil))
}

func TestGater_SecuredBlocked(t *testing.T) {
	g := NewGater()
	peerID := peer.ID("blocked-peer")
	g.BlockPeer(peerID)

	assert.False(t, g.InterceptSecured(0, peerID, nil))
}
