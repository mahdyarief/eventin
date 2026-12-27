DROP INDEX IF EXISTS idx_events_location_id;
DROP INDEX IF EXISTS idx_events_speaker_id;

ALTER TABLE "events"
  DROP COLUMN IF EXISTS "location_id",
  DROP COLUMN IF EXISTS "speaker_id";

DROP TABLE IF EXISTS "locations";
DROP TABLE IF EXISTS "speakers";
