-- Integration API keys: only the SHA-256 hash of the raw "evk_..." key is
-- stored; key_prefix lets an admin recognise a key without revealing it.
CREATE TABLE api_keys (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    name         text NOT NULL,
    key_prefix   text NOT NULL,
    key_hash     text NOT NULL UNIQUE,
    scopes       text[] NOT NULL DEFAULT '{}',
    last_used_at timestamptz,
    expires_at   timestamptz,
    revoked_at   timestamptz,
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);

-- Outgoing webhooks: secret_enc holds the HMAC secret encrypted with
-- ticketcrypto; events lists the event types the endpoint subscribes to.
CREATE TABLE webhooks (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    name         text NOT NULL,
    url          text NOT NULL,
    secret_enc   text NOT NULL,
    events       text[] NOT NULL DEFAULT '{}',
    active       boolean NOT NULL DEFAULT true,
    last_status  integer,
    last_error   text,
    last_sent_at timestamptz,
    created_by   uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at   timestamptz NOT NULL DEFAULT now()
);
-- Dispatch reads active webhooks subscribed to one event type.
CREATE INDEX webhooks_active_events_idx ON webhooks USING gin (events) WHERE active;
