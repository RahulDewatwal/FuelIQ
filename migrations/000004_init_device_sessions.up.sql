-- 000004_init_device_sessions.up.sql
-- Tracks active login sessions per device.
-- Kept minimal for MVP; extend with push_token, device_model later.

BEGIN;

CREATE TABLE IF NOT EXISTS device_sessions (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform     VARCHAR(20),            -- 'web' | 'android' | 'ios'
    user_agent   TEXT,
    ip_address   TEXT,                   -- stored as text; validated at app layer
    last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_device_sessions_user_id ON device_sessions(user_id);

COMMIT;
