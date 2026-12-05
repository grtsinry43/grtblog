-- +goose Up
CREATE TABLE IF NOT EXISTS extension_sources (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(120) NOT NULL,
    git_url TEXT NOT NULL UNIQUE,
    ref VARCHAR(128) NOT NULL DEFAULT 'main',
    namespace VARCHAR(64) NOT NULL DEFAULT '',
    auth_token_enc TEXT NOT NULL DEFAULT '',
    last_commit_sha VARCHAR(64) NOT NULL DEFAULT '',
    last_synced_at TIMESTAMPTZ,
    last_error TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS extensions (
    id BIGSERIAL PRIMARY KEY,
    source_id BIGINT NOT NULL REFERENCES extension_sources(id) ON DELETE RESTRICT,
    ext_id VARCHAR(128) NOT NULL UNIQUE,
    namespace VARCHAR(64) NOT NULL,
    name VARCHAR(64) NOT NULL,
    kind VARCHAR(32) NOT NULL,
    version VARCHAR(64) NOT NULL,
    isolation VARCHAR(16) NOT NULL DEFAULT 'shadow',
    commit_sha VARCHAR(64) NOT NULL,
    files_digest VARCHAR(64) NOT NULL,
    manifest JSONB NOT NULL,
    lockfile JSONB NOT NULL,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    previous_version VARCHAR(64) NOT NULL DEFAULT '',
    previous_commit_sha VARCHAR(64) NOT NULL DEFAULT '',
    previous_files_digest VARCHAR(64) NOT NULL DEFAULT '',
    previous_manifest JSONB,
    previous_lockfile JSONB,
    installed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_extensions_source_id ON extensions(source_id);
CREATE INDEX IF NOT EXISTS idx_extensions_kind_enabled ON extensions(kind, enabled);

-- +goose Down
DROP INDEX IF EXISTS idx_extensions_kind_enabled;
DROP INDEX IF EXISTS idx_extensions_source_id;
DROP TABLE IF EXISTS extensions;
DROP TABLE IF EXISTS extension_sources;
