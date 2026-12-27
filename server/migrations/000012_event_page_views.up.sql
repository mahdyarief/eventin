CREATE TABLE IF NOT EXISTS "event_page_views" (
  "event_id" UUID NOT NULL REFERENCES "events"("id") ON DELETE CASCADE,
  "view_date" DATE NOT NULL,
  "view_count" BIGINT NOT NULL DEFAULT 0 CHECK ("view_count" >= 0),
  PRIMARY KEY ("event_id", "view_date")
);
