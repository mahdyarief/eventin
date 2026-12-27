ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "allow_family_registration" boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS "max_tickets_per_contact" integer NOT NULL DEFAULT 1
    CHECK ("max_tickets_per_contact" >= 1 AND "max_tickets_per_contact" <= 20);

ALTER TABLE "registrations"
  ADD COLUMN IF NOT EXISTS "registration_group_id" uuid;

-- Allow multiple registrations per (event_id, email) when family registration is enabled.
-- Non-family uniqueness is enforced transactionally under the events FOR UPDATE lock.
ALTER TABLE "registrations"
  DROP CONSTRAINT IF EXISTS "registrations_event_id_email_key";

CREATE INDEX IF NOT EXISTS "registrations_event_id_email_idx"
  ON "registrations" ("event_id", lower(trim("email")));

CREATE INDEX IF NOT EXISTS "registrations_group_id_idx"
  ON "registrations" ("registration_group_id")
  WHERE "registration_group_id" IS NOT NULL;
