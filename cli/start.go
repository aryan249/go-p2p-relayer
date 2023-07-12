package cli

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/node"
	"github.com/aryansoni/go-p2p-relayer/internal/relay"
	"github.com/aryansoni/go-p2p-relayer/internal/store"
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the relayer node",
	RunE:  runStart,
}

func runStart(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil {
		return err
	}

	level, err := log.ParseLevel(cfg.LogLevel)
	if err == nil {
		log.SetLevel(level)
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Setup database (optional - skip if no DB URL or connection fails)
	var orders *store.OrderRepository
	var settlements *store.SettlementRepository

	if cfg.DatabaseURL != "" {
		pool, err := store.NewPool(ctx, cfg.DatabaseURL)
		if err != nil {
			log.WithError(err).Warn("database connection failed, running without persistence")
		} else {
			defer pool.Close()
			if err := store.RunMigrations(ctx, pool); err != nil {
				log.WithError(err).Warn("migrations failed")
			}
			orders = store.NewOrderRepository(pool)
			settlements = store.NewSettlementRepository(pool)
		}
	}

	// Create libp2p host
	gater := node.NewGater()
	h, err := node.NewHost(cfg, gater)
	if err != nil {
		return err
	}

	// Create and start relay
	r, err := relay.New(cfg, h, orders, settlements)
	if err != nil {
		return err
	}

	// Handle shutdown signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigCh
		log.Info("shutdown signal received")
		cancel()
	}()

	if err := r.Start(ctx); err != nil {
		if ctx.Err() != nil {
			// Normal shutdown
			r.Stop()
			return nil
		}
		return err
	}

	r.Stop()
	return nil
}
