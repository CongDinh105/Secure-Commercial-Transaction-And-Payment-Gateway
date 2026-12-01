CREATE TABLE IF NOT EXISTS transactions (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    order_id UUID NOT NULL,
    idempotency_key TEXT NOT NULL UNIQUE,
    stripe_session_id TEXT UNIQUE,
    checkout_url TEXT,
    status TEXT NOT NULL CHECK (status IN ('pending','paid','failed')),
    amount BIGINT NOT NULL CHECK (amount > 0),
    currency VARCHAR(3) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS transactions_order_idx ON transactions(order_id);
