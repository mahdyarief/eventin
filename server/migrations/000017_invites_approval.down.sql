DROP INDEX IF EXISTS "registrations_event_approval_idx";

ALTER TABLE "registrations"
  DROP COLUMN IF EXISTS "invite_id",
  DROP COLUMN IF EXISTS "rejected_at",
  DROP COLUMN IF EXISTS "approved_by",
  DROP COLUMN IF EXISTS "approved_at",
  DROP COLUMN IF EXISTS "approval_note",
  DROP COLUMN IF EXISTS "approval_status";

DROP INDEX IF EXISTS "event_invites_event_created_idx";
DROP INDEX IF EXISTS "event_invites_token_hash_idx";
DROP INDEX IF EXISTS "event_invites_event_code_idx";
DROP TABLE IF EXISTS "event_invites";

ALTER TABLE "events"
  DROP COLUMN IF EXISTS "require_approval",
  DROP COLUMN IF EXISTS "is_private";
