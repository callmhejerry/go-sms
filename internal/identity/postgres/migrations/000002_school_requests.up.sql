BEGIN;

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE IF NOT EXISTS school_requests(
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    created_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    legal_name text NOT NULL,
    display_name text NOT NULL,
    slug citext NOT NULL UNIQUE,
    status text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS school_request_documents(
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    request_id uuid NOT NULL REFERENCES school_requests(id) ON DELETE CASCADE,
    type text NOT NULL,
    url text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),

    CONSTRAINT unique_document_type UNIQUE(request_id, type)
);

CREATE INDEX school_request_documents_idx ON school_request_documents(request_id);

COMMIT;