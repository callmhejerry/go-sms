-- name: CreateEmailVerification :exec
INSERT INTO email_verifications(token_hash, user_id, purpose, expires_at)
VALUES ($1, $2,$3, $4);


-- name: UseEmailToken :one
DELETE FROM email_verifications 
WHERE 
    token_hash = $1 
    AND user_id = $2 
    AND purpose = $3 
    AND expires_at > now()
RETURNING *;