-- +goose Up
CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE volunteer_shifts (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, user_id bigint NOT NULL,
 planned_start timestamptz NOT NULL, planned_end timestamptz NOT NULL,
 checked_in_at timestamptz, checked_out_at timestamptz,
 status text NOT NULL DEFAULT 'planned' CHECK(status IN ('planned','active','completed','missed','needs_review','cancelled')),
 revision integer NOT NULL DEFAULT 0, balance_sync_status text NOT NULL DEFAULT 'none',
 reason text, events jsonb NOT NULL DEFAULT '[]', reminded_at timestamptz,
 CHECK(planned_end >= planned_start + interval '1 minute'),
 CHECK(checked_out_at IS NULL OR (checked_in_at IS NOT NULL AND checked_out_at >= checked_in_at)),
 EXCLUDE USING gist (user_id WITH =, tstzrange(planned_start,planned_end,'[)') WITH &&) WHERE (status <> 'cancelled')
);
CREATE INDEX shift_delivery ON volunteer_shifts(id) WHERE balance_sync_status='pending';

-- +goose Down
DROP TABLE volunteer_shifts;
