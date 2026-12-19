-- name: CreateSchool :one
INSERT INTO schools(id, legal_name, display_name, slug)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateSchoolBranch :one
INSERT INTO school_branches
(school_id, code, name, address_line, state, city, lga)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;