CREATE TABLE IF NOT EXISTS idempotency_keys (
    key VARCHAR PRIMARY KEY,
    request_hash VARCHAR NOT NULL,
    user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,     
    response_status INT NOT NULL,
    response_body JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
