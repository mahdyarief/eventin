DROP INDEX IF EXISTS series_certificates_series_identity_uidx;

ALTER TABLE series_certificates
    ADD CONSTRAINT series_certificates_series_id_email_key UNIQUE (series_id, email);
