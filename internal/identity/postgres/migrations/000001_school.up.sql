BEGIN;

CREATE EXTENSION IF NOT EXISTS citext;

CREATE TABLE IF NOT EXISTS schools(
    id uuid PRIMARY KEY,
    legal_name text NOT NULL,
    display_name text NOT NULL,
    slug citext NOT NULL UNIQUE,
    created_at timestamptz NOT NULL DEFAULT now()
);


CREATE TABLE IF NOT EXISTS school_branches(
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    school_id uuid NOT NULL REFERENCES schools(id) ON DELETE CASCADE,
    code citext NOT NULL,
    name text NOT NULL,
    address_line text NOT NULL,
    state text NOT NULL,
    city text NOT NULL,
    lga text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);

COMMIT;