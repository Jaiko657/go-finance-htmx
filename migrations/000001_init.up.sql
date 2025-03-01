CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE users (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    email text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE categories (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('income', 'expense')),
    is_archived boolean NOT NULL DEFAULT false,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX idx_categories_user_id_kind ON categories(user_id, kind);

CREATE TABLE transactions (
    id uuid PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    occurred_on date NOT NULL,
    kind text NOT NULL CHECK (kind IN ('income', 'expense')),
    amount_cents bigint NOT NULL,
    currency text NOT NULL,
    category_id uuid NOT NULL REFERENCES categories(id) ON DELETE RESTRICT,
    merchant text NOT NULL DEFAULT '',
    note text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

CREATE INDEX idx_transactions_user_id_occurred_on ON transactions(user_id, occurred_on DESC);
CREATE INDEX idx_transactions_user_id_category_id ON transactions(user_id, category_id);
CREATE INDEX idx_transactions_user_id_kind ON transactions(user_id, kind);
