CREATE TABLE event_volunteers (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    name text NOT NULL,
    phone text NOT NULL DEFAULT '',
    email text NOT NULL DEFAULT '',
    role text NOT NULL,
    status text NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'standby', 'inactive')),
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);

CREATE INDEX event_volunteers_event_idx
    ON event_volunteers (event_id, name, id);

CREATE TABLE event_volunteer_shifts (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    volunteer_id uuid NOT NULL REFERENCES event_volunteers(id) ON DELETE CASCADE,
    session_id uuid REFERENCES event_sessions(id) ON DELETE SET NULL,
    task text NOT NULL,
    location text NOT NULL DEFAULT '',
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    notes text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    CHECK (ends_at > starts_at)
);

CREATE INDEX event_volunteer_shifts_event_time_idx
    ON event_volunteer_shifts (event_id, starts_at, id);

CREATE INDEX event_volunteer_shifts_volunteer_idx
    ON event_volunteer_shifts (volunteer_id, starts_at);
