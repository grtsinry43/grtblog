-- +goose Up
CREATE TABLE IF NOT EXISTS annual_report (
    year INT PRIMARY KEY,
    preferences JSONB NOT NULL DEFAULT '{}'::jsonb,
    ai_report JSONB NOT NULL DEFAULT '{}'::jsonb,
    model_id VARCHAR(200) NOT NULL DEFAULT '',
    provider_name VARCHAR(100) NOT NULL DEFAULT '',
    data_snapshot_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
DROP TABLE IF EXISTS annual_report;
