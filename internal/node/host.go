package node

import (
	"crypto/rand"
	"fmt"
	"os"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/connmgr"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/config"
)

// NewHost creates a libp2p host with the given configuration.
func NewHost(cfg *config.Config, gater connmgr.ConnectionGater) (host.Host, error) {
	privKey, err := loadOrGenerateKey(cfg.PrivateKeyPath)
	if err != nil {
		return nil, fmt.Errorf("loading key: %w", err)
	}

	opts := []libp2p.Option{
		libp2p.ListenAddrStrings(cfg.ListenAddrs...),
		libp2p.Identity(privKey),
	}

	if gater != nil {
		opts = append(opts, libp2p.ConnectionGater(gater))
	}

	h, err := libp2p.New(opts...)
	if err != nil {
		return nil, fmt.Errorf("creating libp2p host: %w", err)
	}

	log.WithFields(log.Fields{
		"peer_id": h.ID().String(),
		"addrs":   h.Addrs(),
	}).Info("libp2p host started")

	return h, nil
}

func loadOrGenerateKey(path string) (crypto.PrivKey, error) {
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			return nil, fmt.Errorf("reading key file: %w", err)
		}
		key, err := crypto.UnmarshalPrivateKey(data)
		if err != nil {
			return nil, fmt.Errorf("unmarshaling key: %w", err)
		}
		return key, nil
	}

	key, _, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}
	return key, nil
}
