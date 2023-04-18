package node

import (
	"testing"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/aryansoni/go-p2p-relayer/internal/config"
)

func TestNewHost(t *testing.T) {
	cfg := &config.Config{ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"}}
	h, err := NewHost(cfg, nil)
	require.NoError(t, err)
	defer h.Close()
	assert.NotEmpty(t, h.ID())
}
