CREATE TABLE event_sessions (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    title text NOT NULL CHECK (char_length(title) > 0 AND char_length(title) <= 200),
    starts_at timestamptz NOT NULL,
    ends_at timestamptz NOT NULL,
    location text NOT NULL DEFAULT '' CHECK (char_length(location) <= 250),
    speaker text NOT NULL DEFAULT '' CHECK (char_length(speaker) <= 200),
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    CHECK (ends_at > starts_at)
);

CREATE INDEX event_sessions_event_order_idx ON event_sessions (event_id, sort_order, starts_at, id);
