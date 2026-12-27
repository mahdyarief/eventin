ALTER TABLE events
  ADD COLUMN IF NOT EXISTS allow_reentry boolean NOT NULL DEFAULT false;

ALTER TABLE checkins
  ADD COLUMN IF NOT EXISTS status text NOT NULL DEFAULT 'checked_in'
    CHECK (status IN ('checked_in', 'checked_out', 'undone')),
  ADD COLUMN IF NOT EXISTS checked_out_at timestamptz,
  ADD COLUMN IF NOT EXISTS checked_out_by uuid REFERENCES users(id) ON DELETE SET NULL,
  ADD COLUMN IF NOT EXISTS checked_out_gate text NOT NULL DEFAULT '',
  ADD COLUMN IF NOT EXISTS reentry_count integer NOT NULL DEFAULT 0 CHECK (reentry_count >= 0);

CREATE INDEX IF NOT EXISTS checkins_status_idx
  ON checkins (status);

ALTER TABLE checkin_scan_logs
  DROP CONSTRAINT IF EXISTS checkin_scan_logs_status_check;
ALTER TABLE checkin_scan_logs
  ADD CONSTRAINT checkin_scan_logs_status_check
    CHECK (status IN (
      'accepted',
      'already_checked_in',
      'denied',
      'wrong_session',
      'wrong_event',
      'revoked',
      'checked_out',
      'reentered',
      'reentry_denied'
    ));

CREATE TABLE IF NOT EXISTS checkin_audit_logs (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    ticket_id uuid REFERENCES tickets(id) ON DELETE SET NULL,
    registration_id uuid NOT NULL REFERENCES registrations(id) ON DELETE CASCADE,
    action text NOT NULL CHECK (action IN ('undo', 'correction', 'check_out', 'reentry')),
    actor_id uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    acted_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    gate text NOT NULL DEFAULT '',
    reason text NOT NULL DEFAULT '',
    previous_checked_at timestamptz,
    previous_gate text NOT NULL DEFAULT '',
    previous_status text NOT NULL DEFAULT ''
);

CREATE INDEX IF NOT EXISTS checkin_audit_logs_event_time_idx
  ON checkin_audit_logs (event_id, acted_at DESC, id DESC);

CREATE INDEX IF NOT EXISTS checkin_audit_logs_registration_idx
  ON checkin_audit_logs (registration_id, acted_at DESC);
