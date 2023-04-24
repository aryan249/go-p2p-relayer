package node

import (
	"context"
	"fmt"
	"testing"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupDHT_TwoPeersConnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h1, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h1.Close()

	h2, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h2.Close()

	_, err = SetupDHT(ctx, h1, nil)
	require.NoError(t, err)

	// Use h1's address as bootstrap peer for h2
	addr := fmt.Sprintf("%s/p2p/%s", h1.Addrs()[0], h1.ID())
	_, err = SetupDHT(ctx, h2, []string{addr})
	require.NoError(t, err)

	// h2 should be connected to h1
	assert.Contains(t, h2.Network().Peers(), h1.ID())
}

func TestGater_BlockUnblockIntegration(t *testing.T) {
	g := NewGater()
	pid := peer.ID("test-peer")

	g.BlockPeer(pid)
	assert.True(t, g.isBlocked(pid))
	assert.False(t, g.InterceptPeerDial(pid))
	assert.False(t, g.InterceptAddrDial(pid, nil))
	assert.False(t, g.InterceptSecured(0, pid, nil))

	g.UnblockPeer(pid)
	assert.False(t, g.isBlocked(pid))
	assert.True(t, g.InterceptPeerDial(pid))
}

func TestMdnsNotifee_SelfDiscovery(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	n := &mdnsNotifee{host: h}

	// Self-discovery should be a no-op
	n.HandlePeerFound(peer.AddrInfo{ID: h.ID()})
	// No peers connected (only discovered self)
	assert.Empty(t, h.Network().Peers())
}
