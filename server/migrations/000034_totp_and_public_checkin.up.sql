-- Rolling TOTP QR is opt-in per event; each ticket's shared secret is
-- generated on first use and stored AES-256-GCM encrypted (ticketcrypto).
ALTER TABLE events ADD COLUMN totp_enabled boolean NOT NULL DEFAULT false;
ALTER TABLE tickets ADD COLUMN totp_secret_enc text;

-- Tokenized check-in links for ad-hoc volunteers. Only the SHA-256 of the
-- token is stored; the raw token is shown once, at creation.
CREATE TABLE public_checkin_links (
    id         uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id   uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    label      text NOT NULL,
    token_hash bytea NOT NULL UNIQUE,
    gate       text NOT NULL,
    expires_at timestamptz NOT NULL,
    revoked_at timestamptz,
    created_by uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX public_checkin_links_event_idx ON public_checkin_links (event_id, created_at DESC);
