ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "enable_area_quota" boolean NOT NULL DEFAULT false,
  ADD COLUMN IF NOT EXISTS "ikhwan_capacity" integer CHECK ("ikhwan_capacity" IS NULL OR "ikhwan_capacity" >= 0),
  ADD COLUMN IF NOT EXISTS "akhwat_capacity" integer CHECK ("akhwat_capacity" IS NULL OR "akhwat_capacity" >= 0),
  ADD COLUMN IF NOT EXISTS "ikhwan_gate" text NOT NULL DEFAULT '' CHECK (char_length("ikhwan_gate") <= 150),
  ADD COLUMN IF NOT EXISTS "akhwat_gate" text NOT NULL DEFAULT '' CHECK (char_length("akhwat_gate") <= 150);

ALTER TABLE "event_sessions"
  ADD COLUMN IF NOT EXISTS "capacity" integer CHECK ("capacity" IS NULL OR "capacity" >= 1),
  ADD COLUMN IF NOT EXISTS "gate" text NOT NULL DEFAULT '' CHECK (char_length("gate") <= 150);

ALTER TABLE "registrations"
  ADD COLUMN IF NOT EXISTS "session_id" uuid REFERENCES "event_sessions"("id") ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS "area" text NOT NULL DEFAULT '' CHECK ("area" IN ('', 'ikhwan', 'akhwat')),
  ADD COLUMN IF NOT EXISTS "gate" text NOT NULL DEFAULT '' CHECK (char_length("gate") <= 150);

CREATE INDEX IF NOT EXISTS "registrations_event_session_idx"
  ON "registrations" ("event_id", "session_id")
  WHERE "session_id" IS NOT NULL;

CREATE INDEX IF NOT EXISTS "registrations_event_area_idx"
  ON "registrations" ("event_id", "area")
  WHERE "area" <> '';
