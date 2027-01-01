ALTER TABLE events
    DROP COLUMN IF EXISTS subtitle,
    DROP COLUMN IF EXISTS organizer_name,
    DROP COLUMN IF EXISTS hijri_date,
    DROP COLUMN IF EXISTS end_time_label,
    DROP COLUMN IF EXISTS require_phone;
