-- name: CreateSchoolRequest :one
INSERT INTO school_requests(id, legal_name, display_name, slug, status, created_by)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;
