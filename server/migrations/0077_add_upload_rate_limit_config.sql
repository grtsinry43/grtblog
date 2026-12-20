-- +goose Up
INSERT INTO sys_config (
    config_key,
    value,
    is_sensitive,
    group_path,
    label,
    description,
    value_type,
    default_value,
    visible_when,
    sort,
    meta
)
VALUES
    (
        'upload.rateLimit.enabled',
        'false',
        false,
        'security/uploadGuard',
        '启用图片防刷限流',
        '开启后对 /uploads/ 静态图片按单图维度进行频率限制，命中时返回内嵌 Cloudflare Turnstile 的质询页并由前台自动无缝接管。',
        'bool',
        'false',
        '[]'::jsonb,
        10,
        '{"inputType":"switch"}'::jsonb
    ),
    (
        'upload.rateLimit.windowSeconds',
        '60',
        false,
        'security/uploadGuard',
        '限流统计窗口(秒)',
        '单次限流计数的滚动有效期，默认 60 秒。',
        'number',
        '60',
        '[{"key":"upload.rateLimit.enabled","op":"eq","value":true}]'::jsonb,
        20,
        '{"min":10,"max":3600,"unit":"s"}'::jsonb
    ),
    (
        'upload.rateLimit.maxPerImagePerIP',
        '20',
        false,
        'security/uploadGuard',
        '单图单 IP 上限',
        '同一 IP 在时间窗内访问同一张图片的最大次数（防止更换 User-Agent 绕过）。',
        'number',
        '20',
        '[{"key":"upload.rateLimit.enabled","op":"eq","value":true}]'::jsonb,
        30,
        '{"min":1,"max":1000}'::jsonb
    ),
    (
        'upload.rateLimit.maxPerImagePerIPUA',
        '15',
        false,
        'security/uploadGuard',
        '单图单 IP+UA 上限',
        '同一 IP 与 User-Agent 组合在时间窗内访问同一张图片的最大次数。',
        'number',
        '15',
        '[{"key":"upload.rateLimit.enabled","op":"eq","value":true}]'::jsonb,
        40,
        '{"min":1,"max":1000}'::jsonb
    ),
    (
        'upload.rateLimit.maxTotalPerIP',
        '200',
        false,
        'security/uploadGuard',
        '单 IP 全站图片总量上限',
        '同一 IP 在时间窗内访问所有 /uploads/ 图片的总次数兜底（填 0 表示不限制总量）。',
        'number',
        '200',
        '[{"key":"upload.rateLimit.enabled","op":"eq","value":true}]'::jsonb,
        50,
        '{"min":0,"max":10000}'::jsonb
    ),
    (
        'upload.rateLimit.excludeThumbnails',
        'true',
        false,
        'security/uploadGuard',
        '豁免缩略图限流',
        '开启后 /uploads/thumbnails/ 下的小缩略图不计入限流，减少相册与列表页误触。',
        'bool',
        'true',
        '[{"key":"upload.rateLimit.enabled","op":"eq","value":true}]'::jsonb,
        60,
        '{"inputType":"switch"}'::jsonb
    )
ON CONFLICT (config_key) DO NOTHING;

-- +goose Down
DELETE FROM sys_config WHERE config_key IN (
    'upload.rateLimit.enabled',
    'upload.rateLimit.windowSeconds',
    'upload.rateLimit.maxPerImagePerIP',
    'upload.rateLimit.maxPerImagePerIPUA',
    'upload.rateLimit.maxTotalPerIP',
    'upload.rateLimit.excludeThumbnails'
);
