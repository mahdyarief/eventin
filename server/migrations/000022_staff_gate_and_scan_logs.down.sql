DROP TABLE IF EXISTS checkin_scan_logs;

DROP INDEX IF EXISTS event_staff_event_session_idx;

ALTER TABLE event_staff
  DROP COLUMN IF EXISTS assigned_session_id,
  DROP COLUMN IF EXISTS assigned_gate;
