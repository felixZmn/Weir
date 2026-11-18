CREATE TABLE IF NOT EXISTS sync_credentials (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    label       TEXT,
    secret_hash BYTEA NOT NULL,
    prefix      TEXT,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS sync_credentials_user_id_idx ON sync_credentials (user_id);

CREATE TABLE IF NOT EXISTS greader_sessions (
    id                UUID PRIMARY KEY,
    user_id           UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    credential_id     UUID NOT NULL REFERENCES sync_credentials(id) ON DELETE CASCADE,
    auth_token_hash   BYTEA NOT NULL,
    auth_token_prefix TEXT NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at        TIMESTAMPTZ NOT NULL,
    revoked_at        TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS greader_sessions_prefix_idx ON greader_sessions (auth_token_prefix);
CREATE INDEX IF NOT EXISTS greader_sessions_credential_id_idx ON greader_sessions (credential_id);

CREATE TABLE IF NOT EXISTS greader_edit_tokens (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_id  UUID NOT NULL REFERENCES greader_sessions(id) ON DELETE CASCADE,
    token_hash  BYTEA NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS greader_edit_tokens_session_id_idx ON greader_edit_tokens (session_id);
