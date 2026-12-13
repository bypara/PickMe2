-- +goose Up
CREATE TABLE work_time_adjustments (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, shift_id bigint NOT NULL UNIQUE,
 user_id bigint NOT NULL, delta_minutes integer NOT NULL, reason text NOT NULL,
 source_revision integer NOT NULL, created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX time_history ON work_time_adjustments(user_id,id DESC);

-- +goose Down
DROP TABLE work_time_adjustments;
