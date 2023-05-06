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
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	h, err := node.NewHost(cfg, nil)
	if err != nil {
		return err
	}
	defer h.Close()

	fmt.Printf("Local Peer ID: %s\n", h.ID())
	fmt.Printf("Listening on:\n")
	for _, addr := range h.Addrs() {
		fmt.Printf("  %s/p2p/%s\n", addr, h.ID())
	}

	if len(cfg.BootstrapPeers) > 0 {
		if _, err := node.SetupDHT(ctx, h, cfg.BootstrapPeers); err != nil {
			return fmt.Errorf("DHT setup: %w", err)
		}
	}

	if cfg.EnableMDNS {
		if err := node.SetupMDNS(h); err != nil {
			return fmt.Errorf("MDNS setup: %w", err)
		}
	}

	// Wait for peer discovery
	fmt.Println("\nDiscovering peers...")
	time.Sleep(5 * time.Second)

	peers := h.Network().Peers()
	if len(peers) == 0 {
		fmt.Println("No peers found.")
		return nil
	}

	fmt.Printf("\nConnected peers (%d):\n", len(peers))
	for _, p := range peers {
		addrs := h.Peerstore().Addrs(p)
		fmt.Printf("  %s\n", p)
		for _, addr := range addrs {
			fmt.Printf("    %s\n", addr)
		}
	}

	return nil
}
