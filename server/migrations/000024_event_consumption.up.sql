ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "consumption_enabled" boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS "consumption_portions_per_person" integer NOT NULL DEFAULT 1
    CHECK ("consumption_portions_per_person" >= 1 AND "consumption_portions_per_person" <= 20),
  ADD COLUMN IF NOT EXISTS "consumption_field_key" text NOT NULL DEFAULT ''
    CHECK ("consumption_field_key" = '' OR "consumption_field_key" ~ '^[a-z][a-z0-9_]{0,63}$'),
  ADD COLUMN IF NOT EXISTS "consumption_note" text NOT NULL DEFAULT ''
    CHECK (char_length("consumption_note") <= 300);
