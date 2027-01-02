ALTER TABLE access_audit_logs
    ADD COLUMN api_key_id uuid REFERENCES api_keys (id) ON DELETE SET NULL;
UPDATE api_keys SET revoked_at = now() WHERE revoked_at IS NULL;
