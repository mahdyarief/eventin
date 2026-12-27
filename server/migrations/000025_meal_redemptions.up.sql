CREATE TABLE IF NOT EXISTS "meal_redemptions" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid NOT NULL REFERENCES "events"("id") ON DELETE CASCADE,
  "registration_id" uuid NOT NULL REFERENCES "registrations"("id") ON DELETE CASCADE,
  "ticket_id" uuid NOT NULL REFERENCES "tickets"("id") ON DELETE CASCADE,
  "redeemed_by" uuid NOT NULL REFERENCES "users"("id"),
  "redeemed_at" timestamptz NOT NULL DEFAULT clock_timestamp(),
  "portions" integer NOT NULL CHECK ("portions" >= 1 AND "portions" <= 20),
  "method" text NOT NULL CHECK ("method" IN ('qr', 'code', 'search')),
  "note" text NOT NULL DEFAULT '' CHECK (char_length("note") <= 300),
  CONSTRAINT "meal_redemptions_registration_unique" UNIQUE ("registration_id")
);

CREATE INDEX IF NOT EXISTS "meal_redemptions_event_redeemed_idx"
  ON "meal_redemptions" ("event_id", "redeemed_at" DESC, "id" DESC);

CREATE INDEX IF NOT EXISTS "meal_redemptions_ticket_idx"
  ON "meal_redemptions" ("ticket_id");
