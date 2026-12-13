-- +goose Up
CREATE TABLE meeting_requests (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, animal_id bigint NOT NULL, user_id bigint NOT NULL,
 preferred_at timestamptz NOT NULL, scheduled_at timestamptz, comment text,
 status text NOT NULL DEFAULT 'pending' CHECK(status IN ('pending','approved','rejected','cancelled','completed')),
 created_at timestamptz NOT NULL DEFAULT now(), events jsonb NOT NULL DEFAULT '[]'
);
CREATE INDEX meeting_user ON meeting_requests(user_id,id DESC);
CREATE UNIQUE INDEX one_active_meeting ON meeting_requests(user_id,animal_id) WHERE status IN ('pending','approved');

-- +goose Down
DROP TABLE meeting_requests;
