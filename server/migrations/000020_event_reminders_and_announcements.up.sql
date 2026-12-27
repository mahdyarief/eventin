ALTER TABLE "email_jobs"
  ADD COLUMN IF NOT EXISTS "idempotency_key" text;

ALTER TABLE "email_jobs"
  DROP CONSTRAINT IF EXISTS "email_jobs_kind_check";

ALTER TABLE "email_jobs"
  ADD CONSTRAINT "email_jobs_kind_check"
  CHECK ("kind" IN (
    'ticket',
    'family_tickets',
    'recovery',
    'waitlist_offer',
    'rejection',
    'generic',
    'reminder_h1',
    'reminder_soon',
    'announcement'
  ));

CREATE UNIQUE INDEX IF NOT EXISTS "email_jobs_idempotency_key_idx"
  ON "email_jobs" ("idempotency_key")
  WHERE "idempotency_key" IS NOT NULL AND "idempotency_key" <> '';

CREATE INDEX IF NOT EXISTS "email_jobs_event_kind_status_idx"
  ON "email_jobs" ("event_id", "kind", "status");
