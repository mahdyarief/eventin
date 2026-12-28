ALTER TABLE event_series
    ADD COLUMN IF NOT EXISTS syllabus text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS is_public boolean NOT NULL DEFAULT false;

ALTER TABLE event_series
    DROP CONSTRAINT IF EXISTS event_series_syllabus_check,
    ADD CONSTRAINT event_series_syllabus_check CHECK (char_length(syllabus) <= 10000);

ALTER TABLE event_series_items
    ADD COLUMN IF NOT EXISTS completed_at timestamptz;

ALTER TABLE event_materials
    ADD COLUMN IF NOT EXISTS access_policy text NOT NULL DEFAULT 'attended';

ALTER TABLE event_materials
    DROP CONSTRAINT IF EXISTS event_materials_access_policy_check,
    ADD CONSTRAINT event_materials_access_policy_check
        CHECK (access_policy IN ('public', 'attended', 'catch_up'));

CREATE TABLE IF NOT EXISTS material_accesses (
    material_id uuid NOT NULL REFERENCES event_materials(id) ON DELETE CASCADE,
    registration_id uuid NOT NULL REFERENCES registrations(id) ON DELETE CASCADE,
    first_accessed_at timestamptz NOT NULL DEFAULT now(),
    last_accessed_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (material_id, registration_id)
);

CREATE INDEX IF NOT EXISTS material_accesses_registration_material_idx
    ON material_accesses (registration_id, material_id);
