CREATE TABLE IF NOT EXISTS email_verifications(
    token_hash bytea PRIMARY KEY,
    user_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    purpose text NOT NULL CHECK(purpose IN ('email_verification', 'reset_password')),
    expires_at timestamptz NOT NULL
);