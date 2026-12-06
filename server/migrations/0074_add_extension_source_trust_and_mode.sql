-- +goose Up
ALTER TABLE extension_sources
    ADD COLUMN IF NOT EXISTS trust VARCHAR(16) NOT NULL DEFAULT 'community';

INSERT INTO extension_sources (name, git_url, ref, namespace, trust)
VALUES (
    'GrtBlog 官方扩展源',
    'https://github.com/grtsinry43/grtblog-extensions.git',
    'main',
    'grtblog',
    'official'
)
ON CONFLICT (git_url) DO UPDATE SET
    trust = 'official',
    namespace = CASE WHEN extension_sources.namespace = '' THEN 'grtblog' ELSE extension_sources.namespace END;

INSERT INTO sys_config (config_key, value, is_sensitive, group_path, label, description, value_type, sort, meta)
VALUES
    ('extension.mode', 'official', false, 'extension/internal', '扩展运行模式', '控制扩展中心权限等级：official / community / developer', 'string', 1, '{}'::jsonb),
    ('extension.community_disclaimer_accepted_at', '', false, 'extension/internal', '第三方扩展免责声明同意时间', '管理员同意第三方扩展风险提示的时间戳（RFC3339）', 'string', 2, '{}'::jsonb)
ON CONFLICT (config_key) DO NOTHING;

-- +goose Down
DELETE FROM sys_config WHERE config_key IN (
    'extension.mode',
    'extension.community_disclaimer_accepted_at'
);

ALTER TABLE extension_sources
    DROP COLUMN IF EXISTS trust;
