DROP INDEX IF EXISTS "registrations_event_area_idx";
DROP INDEX IF EXISTS "registrations_event_session_idx";

ALTER TABLE "registrations"
  DROP COLUMN IF EXISTS "gate",
  DROP COLUMN IF EXISTS "area",
  DROP COLUMN IF EXISTS "session_id";

ALTER TABLE "event_sessions"
  DROP COLUMN IF EXISTS "gate",
  DROP COLUMN IF EXISTS "capacity";

ALTER TABLE "events"
  DROP COLUMN IF EXISTS "akhwat_gate",
  DROP COLUMN IF EXISTS "ikhwan_gate",
  DROP COLUMN IF EXISTS "akhwat_capacity",
  DROP COLUMN IF EXISTS "ikhwan_capacity",
  DROP COLUMN IF EXISTS "enable_area_quota";
