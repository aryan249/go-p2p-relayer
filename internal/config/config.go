package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config holds all configuration for the relayer node.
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

func setDefaults() {
	viper.SetDefault("listen_addrs", []string{"/ip4/0.0.0.0/tcp/9000"})
	viper.SetDefault("bootstrap_peers", []string{})
	viper.SetDefault("database_url", "postgres://relayer:relayer@localhost:5432/relayer?sslmode=disable")
	viper.SetDefault("log_level", "info")
	viper.SetDefault("enable_mdns", true)
	viper.SetDefault("matching_interval", "5s")
	viper.SetDefault("threshold_numerator", 2)
	viper.SetDefault("threshold_denominator", 3)
	viper.SetDefault("max_concurrent_workers", 100)
	viper.SetDefault("epoch_duration", "30s")
	viper.SetDefault("private_key_path", "")
}

// Load reads configuration from the given YAML file path.
func Load(path string) (*Config, error) {
	setDefaults()

	viper.SetEnvPrefix("RELAYER")
	viper.AutomaticEnv()

	if path != "" {
		viper.SetConfigFile(path)
		if err := viper.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("reading config: %w", err)
		}
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshaling config: %w", err)
	}

	if err := validate(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func validate(cfg *Config) error {
	if len(cfg.ListenAddrs) == 0 {
		return fmt.Errorf("at least one listen address required")
	}
	if cfg.ThresholdDenominator == 0 {
		return fmt.Errorf("threshold_denominator cannot be zero")
	}
	if cfg.ThresholdNumerator > cfg.ThresholdDenominator {
		return fmt.Errorf("threshold_numerator cannot exceed threshold_denominator")
	}
	if cfg.MaxConcurrentWorkers <= 0 {
		return fmt.Errorf("max_concurrent_workers must be positive")
	}
	return nil
}
