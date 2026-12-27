ALTER TABLE events
    ADD COLUMN IF NOT EXISTS banner_file text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS description_html text NOT NULL DEFAULT '';
