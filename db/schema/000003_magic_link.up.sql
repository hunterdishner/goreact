-- Allow users created via magic link to have no google_sub
ALTER TABLE users ALTER COLUMN google_sub DROP NOT NULL;

-- Email is the shared identity key across all login methods
UPDATE users
SET email = lower(email)
WHERE email <> lower(email);

CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email_lower ON users(lower(email));

ALTER TABLE users DROP CONSTRAINT IF EXISTS chk_users_email_lowercase;
ALTER TABLE users ADD CONSTRAINT chk_users_email_lowercase CHECK (email = lower(email));

-- One-time-use tokens for passwordless email login
CREATE TABLE IF NOT EXISTS magic_link_tokens (
    id            BIGSERIAL PRIMARY KEY,
    user_id       BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash    TEXT NOT NULL UNIQUE,
    expires_at    TIMESTAMPTZ NOT NULL,
    used_at       TIMESTAMPTZ,
    send_welcome  BOOLEAN NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_magic_link_tokens_expires_at ON magic_link_tokens(expires_at);
