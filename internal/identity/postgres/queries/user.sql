-- name: CreateUser :one
INSERT INTO users(email, password_hash, type)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;


-- name: MarkUserAsVerified :one
UPDATE users
SET verified_at = now()
WHERE id = $1
RETURNING *;


-- name: UpdatePassword :exec
UPDATE users 
SET password_hash = $2
WHERE id = $1;


