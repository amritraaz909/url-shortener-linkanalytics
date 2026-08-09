CREATE TABLE IF NOT EXISTS urls (
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code            VARCHAR(32) NOT NULL,
    original_url    TEXT NOT NULL CHECK (char_length(original_url) <= 2048),
    is_custom_alias BOOLEAN NOT NULL DEFAULT FALSE,
    hit_count       BIGINT NOT NULL DEFAULT 0 CHECK (hit_count >= 0),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Every short code (auto-generated or custom alias) must be globally unique;
-- this is the lookup path for GET /{code} and the source of 409s on alias conflicts.
CREATE UNIQUE INDEX IF NOT EXISTS idx_urls_code ON urls (code);

-- Idempotency for auto-generated codes only: a URL shortened twice without a
-- custom alias must return the same code. Scoped to is_custom_alias = FALSE so
-- a user can still request a custom alias for a URL that already has an
-- auto-generated code, without violating this constraint.
CREATE UNIQUE INDEX IF NOT EXISTS idx_urls_original_url_auto
    ON urls (original_url) WHERE is_custom_alias = FALSE;

-- Dedicated sequence for base62 code generation, decoupled from the id column.
-- Atomic and monotonic across concurrent instances, which is what actually
-- guarantees no collisions -- the base62 encoding is just a bijective string
-- mapping on top of it. Gaps from concurrent-insert races are expected and
-- harmless (see db/url_db.go InsertAutoURL).
CREATE SEQUENCE IF NOT EXISTS short_code_seq;
