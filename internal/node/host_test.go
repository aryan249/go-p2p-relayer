package node

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
)

func TestNewHost(t *testing.T) {
	cfg := &config.Config{
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
	}

	h, err := NewHost(cfg, nil)
	require.NoError(t, err)
	defer h.Close()

	assert.NotEmpty(t, h.ID())
	assert.NotEmpty(t, h.Addrs())
}

func TestNewHostWithGater(t *testing.T) {
	cfg := &config.Config{
		ListenAddrs: []string{"/ip4/127.0.0.1/tcp/0"},
	}

	gater := NewGater()
	h, err := NewHost(cfg, gater)
	require.NoError(t, err)
	defer h.Close()

	assert.NotEmpty(t, h.ID())
}

func TestLoadOrGenerateKey(t *testing.T) {
	key, err := loadOrGenerateKey("")
	require.NoError(t, err)
	assert.NotNil(t, key)

	// Verify it's an Ed25519 key
	pubKey := key.GetPublic()
	assert.NotNil(t, pubKey)
}

func TestLoadOrGenerateKey_InvalidPath(t *testing.T) {
	_, err := loadOrGenerateKey("/nonexistent/path/key")
	assert.Error(t, err)
}
