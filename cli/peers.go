package cli

import (
	"context"
	"fmt"
	"time"
	"github.com/spf13/cobra"
	"github.com/aryansoni/go-p2p-relayer/internal/config"
	"github.com/aryansoni/go-p2p-relayer/internal/node"
)

var peersCmd = &cobra.Command{
	Use:   "peers",
	Short: "List connected peers",
	RunE:  runPeers,
}

func runPeers(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load(cfgFile)
	if err != nil { return err }

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	h, err := node.NewHost(cfg, nil)
	if err != nil { return err }
	defer h.Close()

	fmt.Printf("Local Peer ID: %s\n", h.ID())
	return nil
}
