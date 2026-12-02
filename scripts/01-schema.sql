-- Schema inferred from the Go models and repository queries.
CREATE TABLE authors (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE articles_kd7 (
    id TEXT PRIMARY KEY,
    author_id TEXT NOT NULL,
    title TEXT NOT NULL,
    body TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT fk_articles_author FOREIGN KEY (author_id) REFERENCES authors(id)
);

-- Supports the default article ordering and author filtered ordering.
CREATE INDEX idx_articles_created_id
    ON articles_kd7 (created_at DESC, id DESC);
CREATE INDEX idx_articles_author_created_id
    ON articles_kd7 (author_id, created_at DESC, id DESC);
CREATE INDEX idx_authors_name ON authors (name);
