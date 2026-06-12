-- Enable pgvector extension
CREATE EXTENSION IF NOT EXISTS vector;

-- Semantic cache table
CREATE TABLE IF NOT EXISTS semantic_cache (
    id              BIGSERIAL PRIMARY KEY,
    prompt_hash     TEXT NOT NULL,
    prompt          TEXT NOT NULL,
    system_prompt   TEXT,
    model           TEXT NOT NULL,
    response        TEXT NOT NULL,
    embedding       vector(1536),
    token_count     INTEGER NOT NULL DEFAULT 0,
    hit_count       INTEGER NOT NULL DEFAULT 1,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    accessed_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Index for similarity search (IVFFlat with 100 centroids)
CREATE INDEX IF NOT EXISTS idx_semantic_cache_embedding
    ON semantic_cache
    USING ivfflat (embedding vector_cosine_ops)
    WITH (lists = 100);

-- Index for TTL-based eviction sweeps
CREATE INDEX IF NOT EXISTS idx_semantic_cache_accessed
    ON semantic_cache (accessed_at);

-- Unique index for exact-match fast path
CREATE UNIQUE INDEX IF NOT EXISTS idx_semantic_cache_hash
    ON semantic_cache (prompt_hash, model);

-- Usage tracking table
CREATE TABLE IF NOT EXISTS usage_logs (
    id                BIGSERIAL PRIMARY KEY,
    request_id        TEXT NOT NULL UNIQUE,
    user_id           TEXT NOT NULL,
    model             TEXT NOT NULL,
    provider          TEXT NOT NULL,
    prompt_tokens     INTEGER NOT NULL DEFAULT 0,
    completion_tokens INTEGER NOT NULL DEFAULT 0,
    total_tokens      INTEGER GENERATED ALWAYS AS (prompt_tokens + completion_tokens) STORED,
    cost_usd          NUMERIC(10,6) NOT NULL DEFAULT 0,
    cached            BOOLEAN NOT NULL DEFAULT FALSE,
    latency_ms        INTEGER NOT NULL DEFAULT 0,
    status_code       INTEGER NOT NULL,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_usage_user ON usage_logs (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_usage_date ON usage_logs (created_at);

-- User budget tracking
CREATE TABLE IF NOT EXISTS user_budgets (
    user_id       TEXT PRIMARY KEY,
    monthly_budget NUMERIC(10,2) NOT NULL DEFAULT 0,
    current_spend NUMERIC(10,2) NOT NULL DEFAULT 0,
    budget_month   TEXT NOT NULL,
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- API keys (separate from config for runtime management)
CREATE TABLE IF NOT EXISTS api_keys (
    key_hash    TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,
    tier        TEXT NOT NULL DEFAULT 'free',
    label       TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    expires_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_api_keys_user ON api_keys (user_id);
