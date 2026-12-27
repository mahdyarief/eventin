DROP INDEX IF EXISTS "registrations_group_id_idx";
DROP INDEX IF EXISTS "registrations_event_id_email_idx";

ALTER TABLE "registrations"
  DROP COLUMN IF EXISTS "registration_group_id";

ALTER TABLE "events"
  DROP COLUMN IF EXISTS "max_tickets_per_contact",
  DROP COLUMN IF EXISTS "allow_family_registration";

DO $$
BEGIN
  IF NOT EXISTS (
    SELECT 1 FROM pg_constraint WHERE conname = 'registrations_event_id_email_key'
  ) THEN
    ALTER TABLE "registrations"
      ADD CONSTRAINT "registrations_event_id_email_key" UNIQUE ("event_id", "email");
  END IF;
END $$;
