CREATE TABLE events (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    slug text UNIQUE NOT NULL,
    title text NOT NULL,
    speaker text NOT NULL,
    location text NOT NULL,
    gate text NOT NULL,
    starts_at timestamptz NOT NULL,
    timezone text NOT NULL,
    registration_opens_at timestamptz NOT NULL,
    registration_closes_at timestamptz NOT NULL,
    capacity integer NOT NULL CHECK (capacity > 0),
    status text NOT NULL CHECK (status IN ('draft','published','closed')),
    CHECK (registration_opens_at < registration_closes_at)
);

CREATE TABLE event_staff (
    event_id uuid REFERENCES events(id) ON DELETE CASCADE,
    user_id uuid REFERENCES users(id) ON DELETE CASCADE,
    role text NOT NULL CHECK (role IN ('manager','staff')),
    PRIMARY KEY (event_id, user_id)
);

CREATE TABLE registrations (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id),
    name text NOT NULL,
    email text NOT NULL,
    phone text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (event_id, email)
);

CREATE TABLE tickets (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    registration_id uuid NOT NULL UNIQUE REFERENCES registrations(id),
    token_hash bytea NOT NULL UNIQUE,
    code_hash bytea NOT NULL UNIQUE,
    recovery_hash bytea UNIQUE,
    recovery_expires_at timestamptz,
    revoked_at timestamptz
);

CREATE TABLE checkins (
    ticket_id uuid PRIMARY KEY REFERENCES tickets(id),
    checked_by uuid NOT NULL REFERENCES users(id),
    checked_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    gate text NOT NULL
);

CREATE TABLE checkin_requests (
    event_id uuid REFERENCES events(id),
    user_id uuid REFERENCES users(id),
    request_id uuid,
    fingerprint bytea NOT NULL,
    ticket_id uuid NOT NULL REFERENCES checkins(ticket_id),
    accepted boolean NOT NULL,
    PRIMARY KEY (event_id, user_id, request_id)
);
