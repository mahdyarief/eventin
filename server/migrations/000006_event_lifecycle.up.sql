ALTER TABLE events
    DROP CONSTRAINT IF EXISTS events_status_check;

ALTER TABLE events
    ADD CONSTRAINT events_status_check
    CHECK (status IN ('draft', 'published', 'closed', 'cancelled', 'archived'));

ALTER TABLE events
    ADD COLUMN IF NOT EXISTS cancelled_at timestamptz,
    ADD COLUMN IF NOT EXISTS cancel_reason text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS archived_at timestamptz;
