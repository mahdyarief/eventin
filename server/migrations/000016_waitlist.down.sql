DROP INDEX IF EXISTS "waitlist_entries_claim_token_idx";
DROP INDEX IF EXISTS "waitlist_entries_offered_expires_idx";
DROP INDEX IF EXISTS "waitlist_entries_fifo_idx";
DROP INDEX IF EXISTS "waitlist_entries_active_email_idx";
DROP TABLE IF EXISTS "waitlist_entries";

ALTER TABLE "events"
  DROP COLUMN IF EXISTS "waitlist_offer_hours";
