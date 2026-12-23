-- Primary key choice: short_code
-- 1. Redirects (GET /{code}) are ~99% of traffic and always look up by short_code,
--    so the PK B-tree index serves the hot path directly with no extra index lookup.
-- 2. Enforces uniqueness and NOT NULL at the database level (matching store.ErrCodeExists).
-- 3. Avoids a redundant surrogate id column and a second index across millions of rows.
CREATE TABLE IF NOT EXISTS urls (
    short_code TEXT        PRIMARY KEY,
    long_url   TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at TIMESTAMPTZ
);
