CREATE TABLE mfa_backup_codes (
    user_id BIGINT NOT NULL REFERENCES users(id),
    code_hash VARCHAR(64) NOT NULL, -- @sensitive
    used_at TIMESTAMPTZ, -- @nullable
    PRIMARY KEY (user_id, code_hash)
);
