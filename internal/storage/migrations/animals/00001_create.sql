-- +goose Up
CREATE TABLE animals (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name text NOT NULL,
 breed text NOT NULL, found_location text NOT NULL, created_by bigint NOT NULL,
 status text NOT NULL DEFAULT 'available' CHECK (status IN ('available','treatment','adopted')),
 created_at timestamptz NOT NULL DEFAULT now(), archived_at timestamptz
);
CREATE INDEX animal_catalog ON animals(id DESC) WHERE archived_at IS NULL;

-- +goose Down
DROP TABLE animals;
