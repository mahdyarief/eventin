ALTER TABLE "registrations"
  ADD COLUMN IF NOT EXISTS "rsvp_status" text NOT NULL DEFAULT 'pending'
    CHECK ("rsvp_status" IN ('pending', 'attending', 'not_attending')),
  ADD COLUMN IF NOT EXISTS "rsvp_updated_at" timestamptz,
  ADD COLUMN IF NOT EXISTS "cancelled_at" timestamptz;

CREATE INDEX IF NOT EXISTS "registrations_event_active_idx"
  ON "registrations" ("event_id", "session_id", "area")
  WHERE "cancelled_at" IS NULL;
