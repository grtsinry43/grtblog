-- +goose Up
ALTER TABLE article
    ADD COLUMN IF NOT EXISTS presentation JSONB;

ALTER TABLE moment
    ADD COLUMN IF NOT EXISTS presentation JSONB;

ALTER TABLE page
    ADD COLUMN IF NOT EXISTS presentation JSONB;

-- +goose Down
ALTER TABLE page
    DROP COLUMN IF EXISTS presentation;

ALTER TABLE moment
    DROP COLUMN IF EXISTS presentation;

ALTER TABLE article
    DROP COLUMN IF EXISTS presentation;
