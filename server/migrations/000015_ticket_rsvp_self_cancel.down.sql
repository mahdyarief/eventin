DROP INDEX IF EXISTS "registrations_event_active_idx";

ALTER TABLE "registrations"
  DROP COLUMN IF EXISTS "cancelled_at",
  DROP COLUMN IF EXISTS "rsvp_updated_at",
  DROP COLUMN IF EXISTS "rsvp_status";
