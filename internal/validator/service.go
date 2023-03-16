package validator

import (
	"context"
	"fmt"

	"github.com/libp2p/go-libp2p/core/crypto"
	"github.com/libp2p/go-libp2p/core/peer"
	log "github.com/sirupsen/logrus"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// Service handles validation of matched orders.
type Service struct {
	selfID  peer.ID
	privKey crypto.PrivKey
	sigCh   chan<- *types.OrderSignature
}

// NewService creates a validator service.
func NewService(selfID peer.ID, privKey crypto.PrivKey, sigCh chan<- *types.OrderSignature) *Service {
	return &Service{
		selfID:  selfID,
		privKey: privKey,
		sigCh:   sigCh,
	}
}

// HandleMatchedOrder verifies a matched order and produces a signature if valid.
func (s *Service) HandleMatchedOrder(ctx context.Context, mo *types.MatchedOrder) error {
	if err := verifyMatchedOrder(mo); err != nil {
		log.WithError(err).WithField("match_id", mo.ID).Warn("invalid matched order")
		return fmt.Errorf("verification failed: %w", err)
	}

	sigBytes, err := s.privKey.Sign([]byte(mo.ID))
	if err != nil {
		return fmt.Errorf("signing matched order: %w", err)
	}

	sig := &types.OrderSignature{
		MatchID:   mo.ID,
		Signer:    s.selfID,
		Signature: sigBytes,
	}

	select {
	case s.sigCh <- sig:
		log.WithFields(log.Fields{
			"match_id": mo.ID,
			"signer":   s.selfID,
		}).Info("signed matched order")
	case <-ctx.Done():
		return ctx.Err()
	}

	return nil
}

func verifyMatchedOrder(mo *types.MatchedOrder) error {
	if mo.ID == "" {
		return fmt.Errorf("match ID is empty")
	}
	if mo.BuyOrder.ID == "" || mo.SellOrder.ID == "" {
		return fmt.Errorf("order IDs are empty")
	}
	if mo.BuyOrder.Side != types.SideBuy {
		return fmt.Errorf("buy order has wrong side: %v", mo.BuyOrder.Side)
	}
	if mo.SellOrder.Side != types.SideSell {
		return fmt.Errorf("sell order has wrong side: %v", mo.SellOrder.Side)
	}
	if mo.BuyOrder.Pair != mo.SellOrder.Pair {
		return fmt.Errorf("pair mismatch: %s vs %s", mo.BuyOrder.Pair, mo.SellOrder.Pair)
	}
	if mo.BuyOrder.Price.Cmp(mo.SellOrder.Price) < 0 {
		return fmt.Errorf("buy price (%s) < sell price (%s)", mo.BuyOrder.Price, mo.SellOrder.Price)
	}
	if mo.Amount == nil || mo.Amount.Sign() <= 0 {
		return fmt.Errorf("match amount must be positive")
	}
	return nil
}
