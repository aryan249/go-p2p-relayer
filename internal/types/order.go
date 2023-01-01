package types

import "time"

type Side uint8

const (
	SideBuy  Side = 1
	SideSell Side = 2
)

func (s Side) String() string {
	switch s {
	case SideBuy:
		return "BUY"
	case SideSell:
		return "SELL"
	default:
		return "UNKNOWN"
	}
}

type OrderStatus uint8

const (
	OrderStatusPending  OrderStatus = 0
	OrderStatusMatched  OrderStatus = 1
	OrderStatusSettled  OrderStatus = 2
	OrderStatusCanceled OrderStatus = 3
)

type Order struct {
	ID        string    `json:"id"`
	Pair      string    `json:"pair"`
	Side      Side      `json:"side"`
	Trader    string    `json:"trader"`
	Nonce     uint64    `json:"nonce"`
	Signature []byte    `json:"signature,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}
