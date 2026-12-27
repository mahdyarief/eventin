ALTER TABLE events
    DROP COLUMN IF EXISTS archived_at,
    DROP COLUMN IF EXISTS cancel_reason,
    DROP COLUMN IF EXISTS cancelled_at;

ALTER TABLE events
    DROP CONSTRAINT IF EXISTS events_status_check;

UPDATE events SET status = 'closed' WHERE status IN ('cancelled', 'archived');

ALTER TABLE events
    ADD CONSTRAINT events_status_check
    CHECK (status IN ('draft', 'published', 'closed'));
