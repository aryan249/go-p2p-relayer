CREATE TABLE IF NOT EXISTS settlements (
    id TEXT PRIMARY KEY,
    match_id TEXT NOT NULL UNIQUE,
    buy_order_id TEXT NOT NULL,
    sell_order_id TEXT NOT NULL,
    signatures JSONB NOT NULL,
    submitted_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_settlements_match_id ON settlements(match_id);
