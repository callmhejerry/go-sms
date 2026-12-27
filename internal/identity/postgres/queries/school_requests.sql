-- name: CreateSchoolRequest :one
INSERT INTO school_requests(legal_name, display_name, slug, status, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;


-- name: CreateSchoolRequestDocument :one
INSERT INTO school_request_documents(
    request_id, type, url
)
VALUES ($1, $2, $3)
ON CONFLICT (request_id, type) DO UPDATE
SET
    url = excluded.url,
    updated_at = now()
RETURNING *;


-- name: ListSchoolRequest :many
SELECT * FROM school_requests
WHERE created_by = $1;

-- name: ChangeSchoolRequestStatus :one
UPDATE school_requests 
SET 
    status = $2
WHERE id = $1
RETURNING *;


-- name: GetSchoolRequestDocuments :many
SELECT * FROM school_request_documents
WHERE request_id = $1;