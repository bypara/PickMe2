-- +goose Up
CREATE TABLE animal_photos (
 animal_id bigint PRIMARY KEY, content_type text NOT NULL CHECK (content_type IN ('image/jpeg','image/png')),
 data bytea NOT NULL CHECK(octet_length(data) BETWEEN 1 AND 5242880)
);

-- +goose Down
DROP TABLE animal_photos;
