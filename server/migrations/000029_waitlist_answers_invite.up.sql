ALTER TABLE "waitlist_entries"
  ADD COLUMN IF NOT EXISTS "answers" jsonb NOT NULL DEFAULT '{}'::jsonb,
  ADD COLUMN IF NOT EXISTS "invite_id" uuid REFERENCES "event_invites"("id") ON DELETE SET NULL;
