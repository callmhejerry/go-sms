-- name: CreateSession :one
INSERT INTO sessions(token_hash, user_id, expires_at)
VALUES ($1, $2, $3)
RETURNING *;


-- name: GetSession :one
SELECT s.user_id, s.expires_at , u.*
FROM sessions s
JOIN users u ON u.id = s.user_id
WHERE s.token_hash = $1 AND s.expires_at > now();

-- name: DeleteSession :exec
DELETE FROM sessions s
WHERE s.token_hash = $1;
