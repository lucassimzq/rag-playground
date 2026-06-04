CREATE EXTENSION IF NOT EXISTS vector;

CREATE TABLE IF NOT EXISTS profiles (
    id          TEXT PRIMARY KEY,
    name        TEXT NOT NULL,
    role        TEXT NOT NULL,
    industry    TEXT NOT NULL,
    years_exp   INTEGER NOT NULL,
    bio         TEXT NOT NULL,
    embedding   vector(768),
    created_at  TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS profiles_embedding_idx
    ON profiles
    USING hnsw (embedding vector_cosine_ops);
