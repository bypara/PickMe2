-- +goose Up
CREATE TABLE auth_challenges (
 id text PRIMARY KEY, user_id bigint, purpose text NOT NULL, target_email text NOT NULL,
 credentials_version bigint NOT NULL, flow_binding_hash text NOT NULL,
 code_generation integer NOT NULL DEFAULT 1, stage text NOT NULL DEFAULT 'current',
 status text NOT NULL DEFAULT 'pending', operation_result jsonb, created_at timestamptz NOT NULL DEFAULT now(),
 expires_at timestamptz NOT NULL, consumed_at timestamptz
);
CREATE INDEX challenge_expiry ON auth_challenges(expires_at);

-- +goose Down
DROP TABLE auth_challenges;
