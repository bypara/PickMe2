-- +goose Up
CREATE TABLE notifications (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, user_id bigint NOT NULL, type text NOT NULL,
 title text NOT NULL, body text NOT NULL, resource_type text NOT NULL, resource_id text NOT NULL,
 deduplication_key text NOT NULL, created_at timestamptz NOT NULL DEFAULT now(),
 read_at timestamptz, deleted_at timestamptz, UNIQUE(user_id,deduplication_key)
);
CREATE INDEX notification_inbox ON notifications(user_id,id DESC) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE notifications;
