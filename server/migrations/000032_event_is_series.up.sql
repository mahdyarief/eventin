ALTER TABLE events
    ADD COLUMN IF NOT EXISTS is_series boolean NOT NULL DEFAULT false;

UPDATE events e
SET is_series = true
WHERE EXISTS (
    SELECT 1 FROM event_series_items i WHERE i.event_id = e.id
);
