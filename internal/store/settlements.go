package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// SettlementRepository handles settlement persistence.
type SettlementRepository struct {
	pool *pgxpool.Pool
}

// NewSettlementRepository creates a settlement repository.
func NewSettlementRepository(pool *pgxpool.Pool) *SettlementRepository {
	return &SettlementRepository{pool: pool}
}

// Insert persists a settlement record.
func (r *SettlementRepository) Insert(ctx context.Context, s *types.SettlementRecord) error {
	sigsJSON, err := json.Marshal(s.Signatures)
	if err != nil {
		return fmt.Errorf("marshaling signatures: %w", err)
	}

	_, err = r.pool.Exec(ctx,
		`INSERT INTO settlements (id, match_id, buy_order_id, sell_order_id, signatures)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (match_id) DO NOTHING`,
		s.ID, s.MatchID, s.BuyOrderID, s.SellOrderID, sigsJSON,
	)
	if err != nil {
		return fmt.Errorf("inserting settlement: %w", err)
	}
	return nil
}

// GetByMatchID retrieves a settlement by match ID.
func (r *SettlementRepository) GetByMatchID(ctx context.Context, matchID string) (*types.SettlementRecord, error) {
	var s types.SettlementRecord
	var sigsJSON []byte

	err := r.pool.QueryRow(ctx,
		`SELECT id, match_id, buy_order_id, sell_order_id, signatures
		 FROM settlements WHERE match_id = $1`, matchID,
	).Scan(&s.ID, &s.MatchID, &s.BuyOrderID, &s.SellOrderID, &sigsJSON)
	if err != nil {
		return nil, fmt.Errorf("getting settlement %s: %w", matchID, err)
	}

	if err := json.Unmarshal(sigsJSON, &s.Signatures); err != nil {
		return nil, fmt.Errorf("unmarshaling signatures: %w", err)
	}

	return &s, nil
}
