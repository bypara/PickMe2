-- +goose Up
CREATE TABLE animal_medical_profiles (
 animal_id bigint PRIMARY KEY, species text NOT NULL,
 sex text NOT NULL DEFAULT 'unknown' CHECK(sex IN ('unknown','male','female')), birth_date date,
 color text, distinguishing_marks text, microchip_number text UNIQUE CHECK(microchip_number ~ '^[0-9]{15}$'),
 owner_status text NOT NULL DEFAULT 'unknown' CHECK(owner_status IN ('unknown','shelter','private')),
 shelter_name text, owner_name text, owner_phone text
);
CREATE TABLE medical_records (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, animal_id bigint NOT NULL,
 record_type text NOT NULL CHECK(record_type IN ('vaccination','parasite_treatment','note')),
 title text NOT NULL, occurred_on date NOT NULL, product_name text,
 next_due_on date CHECK(next_due_on >= occurred_on), notes text,
 created_by bigint NOT NULL, created_at timestamptz NOT NULL DEFAULT now(), deleted_at timestamptz
);
CREATE INDEX medical_history ON medical_records(animal_id,occurred_on DESC,id DESC) WHERE deleted_at IS NULL;

-- +goose Down
DROP TABLE medical_records;
DROP TABLE animal_medical_profiles;
