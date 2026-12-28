-- name: CreateSchoolRequest :one
INSERT INTO school_requests(legal_name, display_name, slug, status, created_by)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;


-- name: CreateSchoolRequestDocument :one
INSERT INTO school_request_documents(
    request_id,
    type, uploaded_by,
    status, storage_key, storage_provider,
    file_name, size_bytes, content_type
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (request_id, type) DO UPDATE
SET
    uploaded_by = excluded.uploaded_by,
    status = excluded.status,
    storage_key = excluded.storage_key,
    storage_provider = excluded.storage_provider,
    file_name = excluded.file_name,
    size_bytes = excluded.size_bytes,
    content_type = excluded.content_type,
    updated_at = now()
RETURNING *;

-- name: GetSchoolRequestByID :one
SELECT * FROM school_requests
WHERE id = $1;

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


