-- Data prototipe sintetis lengkap (NON-PRODUKSI) untuk Eventin (skema migrasi 000001-000036).
-- Seluruh nama, email (.example), nomor WhatsApp (0800-0000-*), kode undangan,
-- token QR, dan tautan eksternal bersifat fiktif. JANGAN jalankan di database produksi.
--
-- Penggunaan (wajib menggunakan -f agar \ir dapat menemukan berkas bagian):
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed-prototype.sql
--
-- Bersifat idempoten: aman dijalankan berulang kali dengan UUID deterministik
-- pada ruang 01970000-0000-7000-8000-* (tidak berbenturan dengan seed-demo.sql).

BEGIN;

\ir seed-prototype/01-master.sql
\ir seed-prototype/02-events.sql
\ir seed-prototype/03-event-config.sql
\ir seed-prototype/04-registrations.sql
\ir seed-prototype/05-checkins.sql
\ir seed-prototype/06-operations.sql
\ir seed-prototype/07-dauroh-ramadan.sql

COMMIT;
