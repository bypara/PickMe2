-- +goose Up
CREATE TABLE email_messages (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 user_id bigint, source text NOT NULL, recipient text NOT NULL, template text NOT NULL,
 payload bytea, idempotency_key text NOT NULL UNIQUE,
 status text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending','sending','sent','failed','expired')),
 attempts integer NOT NULL DEFAULT 0, next_attempt_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 sent_at timestamptz, provider_message_id text, last_error text
);
CREATE INDEX email_delivery ON email_messages(next_attempt_at,id) WHERE status IN ('pending','sending');

-- +goose Down
DROP TABLE email_messages;
