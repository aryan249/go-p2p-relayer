package store

import (
	"context"
	"fmt"
	"encoding/json"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type SettlementRepository struct {
	pool *pgxpool.Pool
}

func NewSettlementRepository(pool *pgxpool.Pool) *SettlementRepository {
	return &SettlementRepository{pool: pool}
}

func (r *SettlementRepository) Insert(ctx context.Context, s *types.SettlementRecord) error {
	sigsJSON, err := json.Marshal(s.Signatures)
	if err != nil {
		return fmt.Errorf("marshaling signatures: %w", err)
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO settlements (id, match_id, buy_order_id, sell_order_id, signatures)
		 VALUES ($1, $2, $3, $4, $5) ON CONFLICT (match_id) DO NOTHING`,
		s.ID, s.MatchID, s.BuyOrderID, s.SellOrderID, sigsJSON,
	)
	return err
}
