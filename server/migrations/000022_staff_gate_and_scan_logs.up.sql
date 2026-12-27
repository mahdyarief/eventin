ALTER TABLE event_staff
  ADD COLUMN IF NOT EXISTS assigned_gate text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS assigned_session_id uuid REFERENCES event_sessions(id) ON DELETE SET NULL;

CREATE INDEX IF NOT EXISTS event_staff_event_session_idx
  ON event_staff (event_id, assigned_session_id)
  WHERE assigned_session_id IS NOT NULL;

CREATE TABLE checkin_scan_logs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    ticket_id uuid REFERENCES tickets(id) ON DELETE SET NULL,
    registration_id uuid REFERENCES registrations(id) ON DELETE SET NULL,
    session_id uuid REFERENCES event_sessions(id) ON DELETE SET NULL,
    scanned_by uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    scanned_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    gate text NOT NULL DEFAULT '',
    method text NOT NULL CHECK (method IN ('qr', 'code', 'search')),
    status text NOT NULL CHECK (status IN ('accepted', 'already_checked_in', 'denied', 'wrong_session', 'wrong_event', 'revoked')),
    message text NOT NULL DEFAULT '',
    attendee_name text NOT NULL DEFAULT ''
);

CREATE INDEX checkin_scan_logs_event_time_idx
  ON checkin_scan_logs (event_id, scanned_at DESC, id DESC);

CREATE INDEX checkin_scan_logs_event_staff_idx
  ON checkin_scan_logs (event_id, scanned_by, scanned_at DESC);

CREATE INDEX checkin_scan_logs_event_status_idx
  ON checkin_scan_logs (event_id, status, scanned_at DESC);
