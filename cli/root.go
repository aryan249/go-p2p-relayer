package cli

import (
	"fmt"
	"os"

	log "github.com/sirupsen/logrus"
	"github.com/spf13/cobra"
)

var cfgFile string

var rootCmd = &cobra.Command{
	Use:   "relayer",
	Short: "Leader-based P2P relayer network",
	Long:  `A P2P relayer network using libp2p with leader election, order matching, and 2/3 signature threshold for settlement.`,
}

// Execute runs the root command.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: config/config.yaml)")

	rootCmd.AddCommand(startCmd)
	rootCmd.AddCommand(publishCmd)
	rootCmd.AddCommand(peersCmd)

	log.SetFormatter(&log.TextFormatter{
		FullTimestamp: true,
	})
}
