ALTER TABLE series_certificates
    DROP CONSTRAINT IF EXISTS series_certificates_series_id_email_key;

CREATE UNIQUE INDEX IF NOT EXISTS series_certificates_series_identity_uidx
    ON series_certificates (series_id, lower(trim(email)), lower(regexp_replace(trim(attendee_name), '\s+', ' ', 'g')));
