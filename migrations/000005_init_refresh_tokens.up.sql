-- 000005_init_refresh_tokens.up.sql
-- Stores hashed refresh tokens for token rotation.
-- Plaintext tokens are NEVER stored; only SHA-256 hashes.

BEGIN;

CREATE TABLE IF NOT EXISTS refresh_tokens (
    id         UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    -- SHA-256 hex of the plaintext token (64 chars).
    token_hash CHAR(64)    NOT NULL UNIQUE,
    device_id  UUID        REFERENCES device_sessions(id) ON DELETE SET NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,             -- NULL = still valid
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id    ON refresh_tokens(user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);

COMMIT;
