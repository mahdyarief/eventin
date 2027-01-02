UPDATE api_keys SET revoked_at = now() WHERE revoked_at IS NULL;
ALTER TABLE access_audit_logs DROP COLUMN IF EXISTS api_key_id;
