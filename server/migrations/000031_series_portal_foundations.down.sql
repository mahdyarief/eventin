DROP TABLE IF EXISTS material_accesses;

ALTER TABLE event_materials
    DROP CONSTRAINT IF EXISTS event_materials_access_policy_check,
    DROP COLUMN IF EXISTS access_policy;

ALTER TABLE event_series_items
    DROP COLUMN IF EXISTS completed_at;

ALTER TABLE event_series
    DROP CONSTRAINT IF EXISTS event_series_syllabus_check,
    DROP COLUMN IF EXISTS syllabus,
    DROP COLUMN IF EXISTS is_public;
