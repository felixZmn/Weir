CREATE TABLE IF NOT EXISTS feed_icons (
    feed_id         TEXT PRIMARY KEY,
    content         BYTEA,
    media_type      TEXT,
    source_kind     TEXT,
    source_url      TEXT,
    content_sha256  TEXT,
    website_url     TEXT,
    candidates      JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT feed_icons_content_chk CHECK (
        (content IS NULL AND media_type IS NULL AND source_kind IS NULL AND content_sha256 IS NULL)
        OR
        (content IS NOT NULL AND media_type IS NOT NULL AND source_kind IS NOT NULL AND content_sha256 IS NOT NULL)
    ),
    CONSTRAINT feed_icons_size_chk CHECK (content IS NULL OR octet_length(content) <= 1000000),
    CONSTRAINT feed_icons_kind_chk CHECK (
        source_kind IS NULL OR source_kind IN ('feed-icon', 'feed-logo', 'site-favicon', 'host-favicon')
    ),
    CONSTRAINT feed_icons_type_chk CHECK (
        media_type IS NULL OR media_type IN (
            'image/png', 'image/jpeg', 'image/gif', 'image/webp', 'image/x-icon', 'image/svg+xml'
        )
    )
);
