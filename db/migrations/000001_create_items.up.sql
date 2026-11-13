CREATE TABLE IF NOT EXISTS items (
    id              BIGSERIAL PRIMARY KEY,
    feed_id         TEXT NOT NULL,
    item_key        TEXT NOT NULL,
    title           TEXT,
    link            TEXT,
    published_at    TIMESTAMPTZ,
    content_html    TEXT,
    raw_guid        TEXT,
    first_seen_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_seen_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (feed_id, item_key)
);

CREATE INDEX IF NOT EXISTS items_feed_id_idx ON items (feed_id);
