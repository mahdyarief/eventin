-- Admission price (HTM) in whole rupiah; 0 means free. Information only: no payment flow reads it.
-- A constant default adds the column without a table rewrite; the CHECK scans this small table once.
ALTER TABLE events
    ADD COLUMN IF NOT EXISTS price integer NOT NULL DEFAULT 0
        CONSTRAINT events_price_non_negative CHECK (price >= 0);
