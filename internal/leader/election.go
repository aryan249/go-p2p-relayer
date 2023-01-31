package leader

import (
	"crypto/sha256"
	"encoding/binary"
	"sort"

	"github.com/libp2p/go-libp2p/core/peer"
)

// ElectLeader deterministically selects a leader from the peer set for a given epoch.
// All nodes compute the same result without coordination.
func ElectLeader(peers []peer.ID, epoch uint64) peer.ID {
	if len(peers) == 0 {
		return ""
	}
	if len(peers) == 1 {
		return peers[0]
	}

	sorted := make([]peer.ID, len(peers))
	copy(sorted, peers)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i] < sorted[j]
	})

	h := sha256.New()
	epochBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(epochBytes, epoch)
	h.Write(epochBytes)
	for _, p := range sorted {
		h.Write([]byte(p))
	}

	hash := h.Sum(nil)
	idx := binary.BigEndian.Uint64(hash[:8]) % uint64(len(sorted))
	return sorted[idx]
}
// verified
