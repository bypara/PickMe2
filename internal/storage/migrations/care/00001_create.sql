-- +goose Up
CREATE TABLE care_tasks (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, animal_id bigint NOT NULL,
 title text NOT NULL, description text, due_at timestamptz, created_by bigint NOT NULL,
 completed_by bigint, completed_at timestamptz, created_at timestamptz NOT NULL DEFAULT now(),
 updated_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz,
 CHECK((completed_by IS NULL) = (completed_at IS NULL))
);
CREATE INDEX checklist ON care_tasks(animal_id,id DESC) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE care_tasks;
