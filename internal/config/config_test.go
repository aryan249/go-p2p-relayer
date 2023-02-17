package config

import (
	"os"
	"path/filepath"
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
	assert.Equal(t, 2, cfg.ThresholdNumerator)
	assert.Equal(t, 3, cfg.ThresholdDenominator)
	assert.Equal(t, 100, cfg.MaxConcurrentWorkers)
}

func TestLoadFromFile(t *testing.T) {
	content := `
listen_addrs:
  - "/ip4/0.0.0.0/tcp/8000"
log_level: "debug"
enable_mdns: false
threshold_numerator: 1
threshold_denominator: 2
max_concurrent_workers: 50
`
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	require.NoError(t, os.WriteFile(path, []byte(content), 0644))

	cfg, err := Load(path)
	require.NoError(t, err)

	assert.Equal(t, []string{"/ip4/0.0.0.0/tcp/8000"}, cfg.ListenAddrs)
	assert.Equal(t, "debug", cfg.LogLevel)
	assert.False(t, cfg.EnableMDNS)
	assert.Equal(t, 1, cfg.ThresholdNumerator)
	assert.Equal(t, 2, cfg.ThresholdDenominator)
	assert.Equal(t, 50, cfg.MaxConcurrentWorkers)
}

func TestValidation_ZeroDenominator(t *testing.T) {
	cfg := &Config{
		ListenAddrs:          []string{"/ip4/0.0.0.0/tcp/9000"},
		ThresholdDenominator: 0,
		MaxConcurrentWorkers: 1,
	}
	err := validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "threshold_denominator cannot be zero")
}

func TestValidation_NumeratorExceedsDenominator(t *testing.T) {
	cfg := &Config{
		ListenAddrs:          []string{"/ip4/0.0.0.0/tcp/9000"},
		ThresholdNumerator:   3,
		ThresholdDenominator: 2,
		MaxConcurrentWorkers: 1,
	}
	err := validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "threshold_numerator cannot exceed")
}

func TestValidation_NoListenAddrs(t *testing.T) {
	cfg := &Config{
		ListenAddrs:          []string{},
		ThresholdDenominator: 3,
		MaxConcurrentWorkers: 1,
	}
	err := validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "at least one listen address")
}

func TestValidation_InvalidWorkers(t *testing.T) {
	cfg := &Config{
		ListenAddrs:          []string{"/ip4/0.0.0.0/tcp/9000"},
		ThresholdDenominator: 3,
		MaxConcurrentWorkers: 0,
	}
	err := validate(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "max_concurrent_workers must be positive")
}
