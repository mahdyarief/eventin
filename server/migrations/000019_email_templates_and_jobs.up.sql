CREATE TABLE IF NOT EXISTS "email_templates" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid REFERENCES "events"("id") ON DELETE CASCADE,
  "subject" text NOT NULL CHECK (char_length(trim("subject")) BETWEEN 1 AND 200),
  "body_html" text NOT NULL CHECK (char_length(trim("body_html")) BETWEEN 1 AND 20000),
  "updated_by" uuid REFERENCES "users"("id") ON DELETE SET NULL,
  "updated_at" timestamptz NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS "email_templates_default_idx"
  ON "email_templates" ((true))
  WHERE "event_id" IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS "email_templates_event_idx"
  ON "email_templates" ("event_id")
  WHERE "event_id" IS NOT NULL;

CREATE TABLE IF NOT EXISTS "email_jobs" (
  "id" uuid PRIMARY KEY DEFAULT gen_random_uuid(),
  "event_id" uuid REFERENCES "events"("id") ON DELETE SET NULL,
  "registration_id" uuid REFERENCES "registrations"("id") ON DELETE SET NULL,
  "kind" text NOT NULL CHECK ("kind" IN ('ticket', 'family_tickets', 'recovery', 'waitlist_offer', 'rejection', 'generic')),
  "recipient" text NOT NULL CHECK (char_length(trim("recipient")) BETWEEN 3 AND 320),
  "subject" text NOT NULL CHECK (char_length(trim("subject")) BETWEEN 1 AND 250),
  "payload" jsonb NOT NULL DEFAULT '{}'::jsonb,
  "status" text NOT NULL DEFAULT 'pending' CHECK ("status" IN ('pending', 'processing', 'sent', 'failed')),
  "attempts" integer NOT NULL DEFAULT 0 CHECK ("attempts" >= 0),
  "max_attempts" integer NOT NULL DEFAULT 5 CHECK ("max_attempts" BETWEEN 1 AND 20),
  "next_attempt_at" timestamptz NOT NULL DEFAULT now(),
  "locked_at" timestamptz,
  "sent_at" timestamptz,
  "last_error" text NOT NULL DEFAULT '',
  "created_at" timestamptz NOT NULL DEFAULT now(),
  "updated_at" timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS "email_jobs_claim_idx"
  ON "email_jobs" ("next_attempt_at", "created_at")
  WHERE "status" = 'pending';

CREATE INDEX IF NOT EXISTS "email_jobs_event_created_idx"
  ON "email_jobs" ("event_id", "created_at" DESC);

CREATE INDEX IF NOT EXISTS "email_jobs_status_created_idx"
  ON "email_jobs" ("status", "created_at" DESC);
