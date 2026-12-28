CREATE TABLE IF NOT EXISTS documents (
    path       text PRIMARY KEY,
    title      text NOT NULL,
    body       text NOT NULL,
    -- Maintained by PostgreSQL; title matches rank higher than body matches.
    search     tsvector GENERATED ALWAYS AS (
        setweight(to_tsvector('english', title), 'A') ||
        setweight(to_tsvector('english', body), 'B')
    ) STORED,
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS documents_search_idx ON documents USING GIN (search);