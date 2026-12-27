-- Store plaintext token and manual code alongside SHA-256 hashes so managers
-- can generate branded ticket PDFs and bulk QR archives for active tickets.
-- Existing legacy tickets remain NULL and are safely skipped in bulk exports.
ALTER TABLE "tickets"
  ADD COLUMN IF NOT EXISTS "token" text,
  ADD COLUMN IF NOT EXISTS "code" text;
