CREATE TABLE IF NOT EXISTS event_materials (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (char_length(btrim(title)) BETWEEN 1 AND 200),
    description text NOT NULL DEFAULT '' CHECK (char_length(description) <= 1000),
    material_type text NOT NULL CHECK (material_type IN ('pdf', 'recording')),
    external_url text NOT NULL DEFAULT '' CHECK (char_length(external_url) <= 1000),
    file_name text NOT NULL DEFAULT '' CHECK (char_length(file_name) <= 128),
    original_name text NOT NULL DEFAULT '' CHECK (char_length(original_name) <= 255),
    file_size bigint NOT NULL DEFAULT 0 CHECK (file_size >= 0),
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT event_materials_source_check CHECK (
        (external_url <> '' AND file_name = '') OR
        (external_url = '' AND file_name <> '' AND material_type = 'pdf')
    )
);

CREATE INDEX IF NOT EXISTS event_materials_event_sort_idx
    ON event_materials (event_id, sort_order, created_at, id);
