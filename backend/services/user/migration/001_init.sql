CREATE TABLE IF NOT EXISTS users (
    id UUID NOT NULL DEFAULT uuidv7(),
    email TEXT NOT NULL UNIQUE,
    hashed_password TEXT NOT NULL,
	role TEXT NOT NULL DEFAULT 'buyer',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
	updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY(id),
    CONSTRAINT valid_role CHECK (role in ('buyer', 'seller'))
);
