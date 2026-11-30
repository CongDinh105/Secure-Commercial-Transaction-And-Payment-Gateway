CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    product_name TEXT NOT NULL CHECK (length(trim(product_name)) BETWEEN 1 AND 200),
    currency VARCHAR(3) NOT NULL DEFAULT 'VND' CHECK (currency = 'VND'),
    price BIGINT NOT NULL CHECK (price > 0),
    stock INTEGER NOT NULL DEFAULT 0 CHECK (stock >= 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
