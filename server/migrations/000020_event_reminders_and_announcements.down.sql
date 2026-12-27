DROP INDEX IF EXISTS "email_jobs_event_kind_status_idx";
DROP INDEX IF EXISTS "email_jobs_idempotency_key_idx";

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
    'generic'
  ));

ALTER TABLE "email_jobs"
  DROP COLUMN IF EXISTS "idempotency_key";
