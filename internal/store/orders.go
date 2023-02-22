package store

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/aryansoni/go-p2p-relayer/internal/types"
)

// OrderRepository handles order persistence.
type OrderRepository struct {
	pool *pgxpool.Pool
}

// NewOrderRepository creates an order repository.
func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{pool: pool}
}

// Insert persists a new order.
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

// GetByID retrieves an order by its ID.
func (r *OrderRepository) GetByID(ctx context.Context, id string) (*types.Order, error) {
	var o types.Order
	var priceStr, amountStr string
	var status types.OrderStatus

	err := r.pool.QueryRow(ctx,
		`SELECT id, pair, side, price, amount, trader, nonce, signature, status, created_at
		 FROM orders WHERE id = $1`, id,
	).Scan(&o.ID, &o.Pair, &o.Side, &priceStr, &amountStr,
		&o.Trader, &o.Nonce, &o.Signature, &status, &o.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("getting order %s: %w", id, err)
	}

	o.Price, _ = new(big.Int).SetString(priceStr, 10)
	o.Amount, _ = new(big.Int).SetString(amountStr, 10)

	return &o, nil
}

// ListPending returns all orders with pending status.
func (r *OrderRepository) ListPending(ctx context.Context) ([]*types.Order, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, pair, side, price, amount, trader, nonce, signature, created_at
		 FROM orders WHERE status = $1 ORDER BY created_at ASC`, types.OrderStatusPending,
	)
	if err != nil {
		return nil, fmt.Errorf("listing pending orders: %w", err)
	}
	defer rows.Close()

	var orders []*types.Order
	for rows.Next() {
		var o types.Order
		var priceStr, amountStr string
		if err := rows.Scan(&o.ID, &o.Pair, &o.Side, &priceStr, &amountStr,
			&o.Trader, &o.Nonce, &o.Signature, &o.CreatedAt); err != nil {
			return nil, fmt.Errorf("scanning order row: %w", err)
		}
		o.Price, _ = new(big.Int).SetString(priceStr, 10)
		o.Amount, _ = new(big.Int).SetString(amountStr, 10)
		orders = append(orders, &o)
	}

	return orders, rows.Err()
}

// UpdateStatus changes an order's status.
func (r *OrderRepository) UpdateStatus(ctx context.Context, id string, status types.OrderStatus) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE orders SET status = $1 WHERE id = $2`, status, id,
	)
	if err != nil {
		return fmt.Errorf("updating order status: %w", err)
	}
	return nil
}

// InsertIfNotExists inserts an order if it doesn't already exist.
func (r *OrderRepository) InsertIfNotExists(ctx context.Context, o *types.Order) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO orders (id, pair, side, price, amount, trader, nonce, signature, status, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		 ON CONFLICT (id) DO NOTHING`,
		o.ID, o.Pair, o.Side, o.Price.String(), o.Amount.String(),
		o.Trader, o.Nonce, o.Signature, types.OrderStatusPending, ensureTime(o.CreatedAt),
	)
	if err != nil {
		return fmt.Errorf("inserting order: %w", err)
	}
	return nil
}

func ensureTime(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now()
	}
	return t
}
