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
)

var startCmd = &cobra.Command{
	Use:   "start",
	Short: "Start the relayer node",
	RunE:  runStart,
}

func runStart(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil { return err }

	level, err := log.ParseLevel(cfg.LogLevel)
	if err == nil { log.SetLevel(level) }

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	gater := node.NewGater()
	h, err := node.NewHost(cfg, gater)
	if err != nil { return err }

	r, err := relay.New(cfg, h, nil, nil)
	if err != nil { return err }

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() { <-sigCh; cancel() }()

	if err := r.Start(ctx); err != nil {
		if ctx.Err() != nil { r.Stop(); return nil }
		return err
	}
	r.Stop()
	return nil
}
