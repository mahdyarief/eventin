ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "waitlist_offer_hours" integer NOT NULL DEFAULT 24
    CHECK ("waitlist_offer_hours" BETWEEN 1 AND 168);

CREATE TABLE IF NOT EXISTS "waitlist_entries" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid NOT NULL REFERENCES "events"("id") ON DELETE CASCADE,
  "session_id" uuid REFERENCES "event_sessions"("id") ON DELETE SET NULL,
  "area" text NOT NULL DEFAULT '' CHECK ("area" IN ('', 'ikhwan', 'akhwat')),
  "name" text NOT NULL CHECK (char_length(trim("name")) BETWEEN 1 AND 150),
  "email" text NOT NULL CHECK (char_length(trim("email")) BETWEEN 3 AND 254),
  "phone" text NOT NULL DEFAULT '' CHECK (char_length("phone") <= 32),
  "status" text NOT NULL DEFAULT 'waiting'
    CHECK ("status" IN ('waiting', 'offered', 'claimed', 'expired', 'cancelled')),
  "claim_token_hash" bytea,
  "offered_at" timestamptz,
  "offer_expires_at" timestamptz,
  "claimed_at" timestamptz,
  "registration_id" uuid REFERENCES "registrations"("id") ON DELETE SET NULL,
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS "waitlist_entries_active_email_idx"
  ON "waitlist_entries" ("event_id", lower(trim("email")))
  WHERE "status" IN ('waiting', 'offered');

CREATE INDEX IF NOT EXISTS "waitlist_entries_fifo_idx"
  ON "waitlist_entries" ("event_id", "created_at", "id")
  WHERE "status" = 'waiting';

CREATE INDEX IF NOT EXISTS "waitlist_entries_offered_expires_idx"
  ON "waitlist_entries" ("event_id", "offer_expires_at")
  WHERE "status" = 'offered';

CREATE UNIQUE INDEX IF NOT EXISTS "waitlist_entries_claim_token_idx"
  ON "waitlist_entries" ("claim_token_hash")
  WHERE "claim_token_hash" IS NOT NULL;
