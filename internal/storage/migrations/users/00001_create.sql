-- +goose Up
CREATE TABLE users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 email text NOT NULL UNIQUE, full_name text NOT NULL, password_hash text NOT NULL,
 role text NOT NULL DEFAULT 'volunteer' CHECK(role IN ('volunteer','admin')),
 active boolean NOT NULL DEFAULT true, email_verified_at timestamptz,
 credentials_version bigint NOT NULL DEFAULT 1, last_operation text,
 email_reminders boolean NOT NULL DEFAULT true, created_at timestamptz NOT NULL DEFAULT now(),
 events jsonb NOT NULL DEFAULT '[]'
);

-- +goose Down
DROP TABLE users;
