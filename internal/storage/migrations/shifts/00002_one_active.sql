-- +goose Up
-- Ранний приход не должен позволять засчитать одни минуты в двух сменах.
CREATE UNIQUE INDEX one_active_shift ON volunteer_shifts(user_id) WHERE status='active';

-- +goose Down
DROP INDEX one_active_shift;
