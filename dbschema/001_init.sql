CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email       VARCHAR(255) NOT NULL UNIQUE,
    username    VARCHAR(100) NOT NULL UNIQUE,
    password_hash TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS accounts (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    balance    NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency   VARCHAR(3) NOT NULL DEFAULT 'RUB' CHECK (currency = 'RUB'),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_accounts_user_id ON accounts(user_id);

CREATE TABLE IF NOT EXISTS cards (
    id                UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id        UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    encrypted_number  TEXT NOT NULL,
    encrypted_expiry  TEXT NOT NULL,
    cvv_hash          TEXT NOT NULL,
    hmac_signature    TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_cards_user_id ON cards(user_id);
CREATE INDEX IF NOT EXISTS idx_cards_account_id ON cards(account_id);

CREATE TABLE IF NOT EXISTS transactions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    account_id  UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    type        VARCHAR(20) NOT NULL CHECK (type IN ('deposit', 'withdraw', 'transfer_in', 'transfer_out', 'payment', 'credit_payment')),
    amount      NUMERIC(18, 2) NOT NULL CHECK (amount > 0),
    description TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_transactions_account_id ON transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at);

CREATE TABLE IF NOT EXISTS credits (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      UUID NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    principal       NUMERIC(18, 2) NOT NULL CHECK (principal > 0),
    rate            NUMERIC(8, 4) NOT NULL CHECK (rate > 0),
    term_months     INT NOT NULL CHECK (term_months > 0),
    monthly_payment NUMERIC(18, 2) NOT NULL CHECK (monthly_payment > 0),
    status          VARCHAR(20) NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'closed', 'defaulted')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_credits_user_id ON credits(user_id);

CREATE TABLE IF NOT EXISTS payment_schedules (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    credit_id      UUID NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    due_date       TIMESTAMPTZ NOT NULL,
    amount         NUMERIC(18, 2) NOT NULL CHECK (amount > 0),
    status         VARCHAR(20) NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'paid', 'overdue')),
    penalty_amount NUMERIC(18, 2) NOT NULL DEFAULT 0 CHECK (penalty_amount >= 0)
);

CREATE INDEX IF NOT EXISTS idx_payment_schedules_credit_id ON payment_schedules(credit_id);
CREATE INDEX IF NOT EXISTS idx_payment_schedules_due_status ON payment_schedules(due_date, status);
