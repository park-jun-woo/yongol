CREATE TABLE user_mfa (
    user_id BIGINT PRIMARY KEY REFERENCES users(id),
    secret_enc VARCHAR(255) NOT NULL, -- @sensitive
    confirmed_at TIMESTAMPTZ, -- @nullable
    last_used_step BIGINT NOT NULL DEFAULT 0,
    failed_attempts INTEGER NOT NULL DEFAULT 0,
    locked_until TIMESTAMPTZ, -- @nullable
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
