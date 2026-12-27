CREATE TABLE IF NOT EXISTS "speakers" (
  "id" UUID PRIMARY KEY NOT NULL DEFAULT uuidv7(),
  "created_at" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updated_at" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "deleted_at" TIMESTAMPTZ,
  "name" VARCHAR(250) NOT NULL,
  "title" VARCHAR(150) NOT NULL DEFAULT '',
  "bio" VARCHAR(1000) NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_speakers_created_at ON "speakers" ("created_at");
CREATE INDEX IF NOT EXISTS idx_speakers_deleted_at ON "speakers" ("deleted_at");
CREATE INDEX IF NOT EXISTS idx_speakers_name ON "speakers" ("name");

CREATE TABLE IF NOT EXISTS "locations" (
  "id" UUID PRIMARY KEY NOT NULL DEFAULT uuidv7(),
  "created_at" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "updated_at" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "deleted_at" TIMESTAMPTZ,
  "name" VARCHAR(250) NOT NULL,
  "address" VARCHAR(500) NOT NULL DEFAULT '',
  "default_gate" VARCHAR(150) NOT NULL DEFAULT '',
  "maps_url" VARCHAR(1000) NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS idx_locations_created_at ON "locations" ("created_at");
CREATE INDEX IF NOT EXISTS idx_locations_deleted_at ON "locations" ("deleted_at");
CREATE INDEX IF NOT EXISTS idx_locations_name ON "locations" ("name");

ALTER TABLE "events"
  ADD COLUMN IF NOT EXISTS "speaker_id" UUID REFERENCES "speakers"("id") ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS "location_id" UUID REFERENCES "locations"("id") ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS idx_events_speaker_id ON "events" ("speaker_id") WHERE "speaker_id" IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_events_location_id ON "events" ("location_id") WHERE "location_id" IS NOT NULL;
