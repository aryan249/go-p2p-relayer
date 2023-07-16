package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

type OrderRepository struct {
	pool *pgxpool.Pool
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

func (r *OrderRepository) Insert(ctx context.Context, o *types.Order) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO orders (id, pair, side, price, amount, trader, nonce, signature, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		o.ID, o.Pair, o.Side, o.Price.String(), o.Amount.String(),
		o.Trader, o.Nonce, o.Signature, types.OrderStatusPending, o.CreatedAt,
	)
	if err != nil {
		return fmt.Errorf("inserting order: %w", err)
	}
	return nil
}
