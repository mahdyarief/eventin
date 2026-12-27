CREATE TABLE IF NOT EXISTS event_series (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,
    slug text UNIQUE NOT NULL,
    title text NOT NULL,
    description text NOT NULL DEFAULT '',
    certificate_threshold_percent integer NOT NULL DEFAULT 75
        CHECK (certificate_threshold_percent >= 1 AND certificate_threshold_percent <= 100),
    certificate_enabled boolean NOT NULL DEFAULT true,
    certificate_signer_name text NOT NULL DEFAULT '',
    certificate_signer_title text NOT NULL DEFAULT '',
    theme_color text NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS event_series_items (
    series_id uuid NOT NULL REFERENCES event_series(id) ON DELETE CASCADE,
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    position integer NOT NULL DEFAULT 1 CHECK (position >= 1),
    PRIMARY KEY (series_id, event_id),
    UNIQUE (event_id)
);

CREATE INDEX IF NOT EXISTS event_series_items_series_pos_idx
    ON event_series_items (series_id, position);

CREATE TABLE IF NOT EXISTS series_certificates (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    series_id uuid NOT NULL REFERENCES event_series(id) ON DELETE CASCADE,
    email text NOT NULL,
    attendee_name text NOT NULL,
    attended_count integer NOT NULL CHECK (attended_count >= 0),
    total_sessions integer NOT NULL CHECK (total_sessions >= 0),
    attendance_percent integer NOT NULL CHECK (attendance_percent >= 0 AND attendance_percent <= 100),
    certificate_number text NOT NULL UNIQUE,
    issued_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (series_id, email)
);

CREATE INDEX IF NOT EXISTS series_certificates_series_issued_idx
    ON series_certificates (series_id, issued_at DESC);
