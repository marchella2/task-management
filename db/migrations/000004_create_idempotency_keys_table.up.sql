CREATE TABLE IF NOT EXISTS idempotency_keys (
    key UUID PRIMARY KEY,
    status VARCHAR(50) NOT NULL,
    response_status INT,
    response_body JSONB,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_idempotency_keys_created_at ON idempotency_keys(created_at);
