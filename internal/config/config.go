package config

import "time"

type Config struct {
	ListenAddrs          []string      `mapstructure:"listen_addrs"`
	BootstrapPeers       []string      `mapstructure:"bootstrap_peers"`
	DatabaseURL          string        `mapstructure:"database_url"`
	LogLevel             string        `mapstructure:"log_level"`
	EnableMDNS           bool          `mapstructure:"enable_mdns"`
	MatchingInterval     time.Duration `mapstructure:"matching_interval"`
	ThresholdNumerator   int           `mapstructure:"threshold_numerator"`
	ThresholdDenominator int           `mapstructure:"threshold_denominator"`
	MaxConcurrentWorkers int           `mapstructure:"max_concurrent_workers"`
	EpochDuration        time.Duration `mapstructure:"epoch_duration"`
	PrivateKeyPath       string        `mapstructure:"private_key_path"`
}
