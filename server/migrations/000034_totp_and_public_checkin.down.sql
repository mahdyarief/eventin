DROP TABLE IF EXISTS public_checkin_links;
ALTER TABLE tickets DROP COLUMN IF EXISTS totp_secret_enc;
ALTER TABLE events DROP COLUMN IF EXISTS totp_enabled;
