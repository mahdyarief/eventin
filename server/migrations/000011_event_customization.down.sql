ALTER TABLE "events"
  DROP COLUMN IF EXISTS "ticket_holder_info",
  DROP COLUMN IF EXISTS "extra_links",
  DROP COLUMN IF EXISTS "cta_text",
  DROP COLUMN IF EXISTS "theme_color";
