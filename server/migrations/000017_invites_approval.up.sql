ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "is_private" boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS "require_approval" boolean NOT NULL DEFAULT false;

CREATE TABLE IF NOT EXISTS "event_invites" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid NOT NULL REFERENCES "events"("id") ON DELETE CASCADE,
  "label" text NOT NULL DEFAULT '' CHECK (char_length("label") <= 150),
  "code" text NOT NULL CHECK (char_length(trim("code")) BETWEEN 4 AND 32),
  "token_hash" bytea NOT NULL,
  "max_uses" integer NOT NULL DEFAULT 1 CHECK ("max_uses" BETWEEN 1 AND 1000),
  "used_count" integer NOT NULL DEFAULT 0 CHECK ("used_count" >= 0 AND "used_count" <= "max_uses"),
  "expires_at" timestamptz,
  "revoked_at" timestamptz,
  "created_by" uuid REFERENCES "users"("id") ON DELETE SET NULL,
  "created_at" timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS "event_invites_event_code_idx"
  ON "event_invites" ("event_id", upper(trim("code")));

CREATE UNIQUE INDEX IF NOT EXISTS "event_invites_token_hash_idx"
  ON "event_invites" ("token_hash");

CREATE INDEX IF NOT EXISTS "event_invites_event_created_idx"
  ON "event_invites" ("event_id", "created_at" DESC);

ALTER TABLE "registrations"
  ADD COLUMN IF NOT EXISTS "approval_status" text NOT NULL DEFAULT 'approved'
    CHECK ("approval_status" IN ('pending', 'approved', 'rejected')),
  ADD COLUMN IF NOT EXISTS "approval_note" text NOT NULL DEFAULT ''
    CHECK (char_length("approval_note") <= 500),
  ADD COLUMN IF NOT EXISTS "approved_at" timestamptz,
  ADD COLUMN IF NOT EXISTS "approved_by" uuid REFERENCES "users"("id") ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS "rejected_at" timestamptz,
  ADD COLUMN IF NOT EXISTS "invite_id" uuid REFERENCES "event_invites"("id") ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS "registrations_event_approval_idx"
  ON "registrations" ("event_id", "approval_status", "created_at" DESC);
