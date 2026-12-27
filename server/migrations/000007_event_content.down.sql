ALTER TABLE events
    DROP COLUMN IF EXISTS description_html,
    DROP COLUMN IF EXISTS banner_file;
