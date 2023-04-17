package node

import (
	"crypto/rand"
	"fmt"

	"github.com/libp2p/go-libp2p/core/crypto"
)

func loadOrGenerateKey(path string) (crypto.PrivKey, error) {
	if path != "" {
		return nil, fmt.Errorf("key file loading not yet implemented")
	}
	key, _, err := crypto.GenerateEd25519Key(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("generating key: %w", err)
	}
	return key, nil
}
