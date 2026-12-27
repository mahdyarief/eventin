ALTER TABLE "events"
  DROP COLUMN IF EXISTS "consumption_note",
  DROP COLUMN IF EXISTS "consumption_field_key",
  DROP COLUMN IF EXISTS "consumption_portions_per_person",
  DROP COLUMN IF EXISTS "consumption_enabled";
