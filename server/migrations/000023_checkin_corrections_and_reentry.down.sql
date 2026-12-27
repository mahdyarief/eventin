DROP TABLE IF EXISTS checkin_audit_logs;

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
      'revoked'
    ));

DROP INDEX IF EXISTS checkins_status_idx;

ALTER TABLE checkins
  DROP COLUMN IF EXISTS reentry_count,
  DROP COLUMN IF EXISTS checked_out_gate,
  DROP COLUMN IF EXISTS checked_out_by,
  DROP COLUMN IF EXISTS checked_out_at,
  DROP COLUMN IF EXISTS status;

ALTER TABLE events
  DROP COLUMN IF EXISTS allow_reentry;
