package validator

import (
	"sync"

	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// ThresholdFunc returns the number of signatures required given the total validator count.
type ThresholdFunc func(total int) int

// DefaultThreshold returns 2/3 threshold (rounded up).
func DefaultThreshold(numerator, denominator int) ThresholdFunc {
	return func(total int) int {
		required := (total * numerator) / denominator
		if (total*numerator)%denominator != 0 {
			required++
		}
		return required
	}
}

// Aggregator collects validator signatures and checks threshold.
type Aggregator struct {
	mu         sync.RWMutex
	signatures map[string][]types.OrderSignature
	seen       map[string]map[string]bool // matchID -> signerID -> seen
	threshold  ThresholdFunc
	totalPeers func() int
}

// NewAggregator creates a signature aggregator.
func NewAggregator(threshold ThresholdFunc, totalPeers func() int) *Aggregator {
	return &Aggregator{
		signatures: make(map[string][]types.OrderSignature),
		seen:       make(map[string]map[string]bool),
		threshold:  threshold,
		totalPeers: totalPeers,
	}
}

// Add records a signature and returns whether the threshold is met.
func (a *Aggregator) Add(sig types.OrderSignature) (ready bool, sigs []types.OrderSignature) {
	a.mu.Lock()
	defer a.mu.Unlock()

	signerKey := sig.Signer.String()

	if _, ok := a.seen[sig.MatchID]; !ok {
		a.seen[sig.MatchID] = make(map[string]bool)
	}

	if a.seen[sig.MatchID][signerKey] {
		return false, nil
	}

	a.seen[sig.MatchID][signerKey] = true
	a.signatures[sig.MatchID] = append(a.signatures[sig.MatchID], sig)

	total := a.totalPeers()
	required := a.threshold(total)
	current := len(a.signatures[sig.MatchID])

	log.WithFields(log.Fields{
		"match_id": sig.MatchID,
		"signer":   sig.Signer,
		"current":  current,
		"required": required,
		"total":    total,
	}).Debug("signature added")

	if current >= required {
		result := make([]types.OrderSignature, len(a.signatures[sig.MatchID]))
		copy(result, a.signatures[sig.MatchID])
		return true, result
	}

	return false, nil
}

// GetSignatures returns collected signatures for a match ID.
func (a *Aggregator) GetSignatures(matchID string) []types.OrderSignature {
	a.mu.RLock()
	defer a.mu.RUnlock()

	sigs := a.signatures[matchID]
	result := make([]types.OrderSignature, len(sigs))
	copy(result, sigs)
	return result
}

// Cleanup removes signatures for a match ID (after settlement).
func (a *Aggregator) Cleanup(matchID string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	delete(a.signatures, matchID)
	delete(a.seen, matchID)
}
