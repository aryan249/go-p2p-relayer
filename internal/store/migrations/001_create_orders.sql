CREATE TABLE IF NOT EXISTS orders (
    id TEXT PRIMARY KEY,
    pair TEXT NOT NULL,
    side SMALLINT NOT NULL,
    price NUMERIC NOT NULL,
    amount NUMERIC NOT NULL,
    trader TEXT NOT NULL,
    nonce BIGINT NOT NULL,
    signature BYTEA,
    status SMALLINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_orders_pair_side_status ON orders(pair, side, status);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
