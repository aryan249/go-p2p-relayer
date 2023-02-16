package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadDefaults(t *testing.T) {
	cfg, err := Load("")
	require.NoError(t, err)
	assert.Equal(t, []string{"/ip4/0.0.0.0/tcp/9000"}, cfg.ListenAddrs)
	assert.Equal(t, "info", cfg.LogLevel)
	assert.True(t, cfg.EnableMDNS)
}
