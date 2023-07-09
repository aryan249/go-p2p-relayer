package node

import (
	"context"
	"testing"

	"github.com/libp2p/go-libp2p"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetupDHT(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	kdht, err := SetupDHT(ctx, h, nil)
	require.NoError(t, err)
	assert.NotNil(t, kdht)
}

func TestSetupDHT_InvalidBootstrapPeer(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	// Invalid addresses are skipped, not fatal
	kdht, err := SetupDHT(ctx, h, []string{"not-a-valid-addr"})
	require.NoError(t, err)
	assert.NotNil(t, kdht)
}

func TestSetupMDNS(t *testing.T) {
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	err = SetupMDNS(h)
	assert.NoError(t, err)
}
