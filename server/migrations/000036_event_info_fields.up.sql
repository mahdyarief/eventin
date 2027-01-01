-- Organizer-supplied event facts, stored verbatim. hijri_date overrides the
-- computed Hijri date; end_time_label is free text such as "Dzuhur".
-- Constant defaults keep ADD COLUMN a metadata-only change (no table rewrite).
ALTER TABLE events
    ADD COLUMN IF NOT EXISTS subtitle text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS organizer_name text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS hijri_date text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS end_time_label text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS require_phone boolean NOT NULL DEFAULT false;
