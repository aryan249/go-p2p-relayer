package relay

import (
	"testing"
	"time"

	"github.com/libp2p/go-libp2p"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
)

func testConfig() *config.Config {
	return &config.Config{
		ListenAddrs:          []string{"/ip4/127.0.0.1/tcp/0"},
		EnableMDNS:           false,
		MatchingInterval:     100 * time.Millisecond,
		ThresholdNumerator:   2,
		ThresholdDenominator: 3,
		MaxConcurrentWorkers: 10,
		EpochDuration:        1 * time.Second,
	}
}

func TestNew(t *testing.T) {
	cfg := testConfig()
	h, err := libp2p.New(libp2p.ListenAddrStrings("/ip4/127.0.0.1/tcp/0"))
	require.NoError(t, err)
	defer h.Close()

	r, err := New(cfg, h, nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, r)
	assert.Equal(t, h.ID(), r.Host().ID())
}

func TestChannels(t *testing.T) {
	ch := NewChannels()
	assert.NotNil(t, ch.IncomingOrders)
	assert.NotNil(t, ch.MatchedOrders)
	assert.NotNil(t, ch.OutgoingSignatures)
	assert.NotNil(t, ch.SettlementReady)
}
