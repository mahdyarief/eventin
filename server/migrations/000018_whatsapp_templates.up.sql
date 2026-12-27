CREATE TABLE IF NOT EXISTS "whatsapp_templates" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid REFERENCES "events"("id") ON DELETE CASCADE,
  "body" text NOT NULL CHECK (char_length(trim("body")) BETWEEN 1 AND 2000),
  "updated_by" uuid REFERENCES "users"("id") ON DELETE SET NULL,
  "updated_at" timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS "whatsapp_templates_default_idx"
  ON "whatsapp_templates" ((true))
  WHERE "event_id" IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS "whatsapp_templates_event_idx"
  ON "whatsapp_templates" ("event_id")
  WHERE "event_id" IS NOT NULL;
