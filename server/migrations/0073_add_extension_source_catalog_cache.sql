-- +goose Up
ALTER TABLE extension_sources
    ADD COLUMN IF NOT EXISTS cached_catalog JSONB;

-- +goose Down
ALTER TABLE extension_sources
    DROP COLUMN IF EXISTS cached_catalog;
