CREATE TABLE IF NOT EXISTS users (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 username TEXT UNIQUE NOT NULL CHECK (username ~ '^[a-z0-9_][a-z0-9_.-]{2,63}$'),
 password_hash TEXT NOT NULL,
 role TEXT NOT NULL CHECK(role IN ('admin','member')),
 enabled BOOLEAN NOT NULL DEFAULT TRUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS auth_sessions (
 token_hash BYTEA PRIMARY KEY CHECK(octet_length(token_hash)=32),
 user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 expires_at TIMESTAMPTZ NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS auth_sessions_expiry_idx ON auth_sessions(expires_at);
CREATE TABLE IF NOT EXISTS project_memberships (
 project_key TEXT NOT NULL CHECK(project_key ~ '^[a-zA-Z0-9_-]{1,64}$'),
 user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 role TEXT NOT NULL CHECK(role IN ('viewer','operator','developer')),
 PRIMARY KEY(project_key,user_id)
);
CREATE TABLE IF NOT EXISTS auth_login_limits (
 username TEXT PRIMARY KEY,
 window_start TIMESTAMPTZ NOT NULL,
 attempts INTEGER NOT NULL CHECK(attempts>0)
);
CREATE TABLE IF NOT EXISTS auth_audit (
 id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 actor_id BIGINT REFERENCES users(id) ON DELETE SET NULL,
 action TEXT NOT NULL,
 target TEXT NOT NULL,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
