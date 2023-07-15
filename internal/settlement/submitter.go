package settlement

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/store"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// Submitter handles settlement submission once signature threshold is met.
type Submitter struct {
	settlements *store.SettlementRepository
}

// NewSubmitter creates a settlement submitter.
func NewSubmitter(settlements *store.SettlementRepository) *Submitter {
	return &Submitter{settlements: settlements}
}

// Submit persists a settlement record.
func (s *Submitter) Submit(ctx context.Context, match *types.MatchedOrder, sigs []types.OrderSignature) error {
	record := &types.SettlementRecord{
		ID:         fmt.Sprintf("settlement-%s", uuid.New().String()),
		Signatures: sigs,
	}

	if match != nil {
		record.MatchID = match.ID
		record.BuyOrderID = match.BuyOrder.ID
		record.SellOrderID = match.SellOrder.ID
	}

	if s.settlements != nil {
		if err := s.settlements.Insert(ctx, record); err != nil {
			return fmt.Errorf("persisting settlement: %w", err)
		}
	}

	log.WithFields(log.Fields{
		"settlement_id": record.ID,
		"match_id":      record.MatchID,
		"signatures":    len(sigs),
	}).Info("settlement submitted")

	return nil
}
