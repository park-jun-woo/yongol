-- name: MfaStart :one
-- +allow-sensitive
INSERT INTO user_mfa (user_id, secret_enc) VALUES (@user_id, @secret_enc)
ON CONFLICT (user_id) DO UPDATE SET secret_enc = EXCLUDED.secret_enc, last_used_step = 0, created_at = NOW()
WHERE user_mfa.confirmed_at IS NULL
RETURNING user_id;

-- name: MfaPending :one
-- +allow-sensitive
SELECT secret_enc, last_used_step FROM user_mfa
WHERE user_id = @user_id AND confirmed_at IS NULL AND created_at > NOW() - CAST(@setup_seconds AS BIGINT) * INTERVAL '1 second';

-- name: MfaConfirm :one
UPDATE user_mfa SET confirmed_at = NOW(), last_used_step = @step
WHERE user_id = @user_id AND confirmed_at IS NULL AND secret_enc = @secret_enc
RETURNING user_id;

-- name: MfaAttempt :one
-- +allow-sensitive
UPDATE user_mfa SET
    failed_attempts = CASE WHEN failed_attempts >= @max_attempts::INTEGER THEN 1 ELSE failed_attempts + 1 END,
    locked_until = CASE WHEN failed_attempts + 1 = @max_attempts::INTEGER OR @max_attempts::INTEGER = 1
        THEN NOW() + CAST(@lockout_seconds AS BIGINT) * INTERVAL '1 second' END
WHERE user_id = @user_id AND confirmed_at IS NOT NULL AND (locked_until IS NULL OR locked_until <= NOW())
RETURNING secret_enc, last_used_step;

-- name: MfaPass :one
UPDATE user_mfa SET last_used_step = @step, failed_attempts = 0, locked_until = NULL
WHERE user_id = @user_id AND confirmed_at IS NOT NULL AND last_used_step < @step
RETURNING user_id;

-- name: MfaBackupReplace :exec
WITH gone AS (DELETE FROM mfa_backup_codes WHERE mfa_backup_codes.user_id = @user_id::BIGINT)
INSERT INTO mfa_backup_codes (user_id, code_hash) SELECT @user_id::BIGINT, unnest(@code_hashes::TEXT[]);

-- name: MfaBackupUse :one
WITH used AS (
    UPDATE mfa_backup_codes AS b SET used_at = NOW()
    WHERE b.user_id = @user_id AND b.code_hash = ANY(@code_hashes::TEXT[]) AND b.used_at IS NULL
    RETURNING b.user_id
)
UPDATE user_mfa AS m SET failed_attempts = 0, locked_until = NULL FROM used WHERE m.user_id = used.user_id
RETURNING m.user_id;

-- name: MfaEnabled :one
SELECT EXISTS (SELECT 1 FROM user_mfa WHERE user_id = @user_id AND confirmed_at IS NOT NULL) AS enabled;

-- name: MfaRemove :exec
WITH codes AS (DELETE FROM mfa_backup_codes AS b WHERE b.user_id = @user_id)
DELETE FROM user_mfa AS m WHERE m.user_id = @user_id;
