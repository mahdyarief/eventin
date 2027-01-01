-- =============================================================================
-- 15. Waitlist FIFO (waiting, offered, expired) + answers & invite_id (000016, 000029)
-- =============================================================================
INSERT INTO waitlist_entries (
    id, event_id, session_id, area, name, email, phone, status,
    claim_token_hash, offered_at, offer_expires_at, claimed_at,
    registration_id, created_at, updated_at, answers, invite_id
)
VALUES
    (
    '01970000-0000-7000-8000-000000000861',
    '01970000-0000-7000-8000-000000000302',
    NULL, '', 'Taufik Antrean 1', 'taufik.wait@eventin.example', '080000000501',
    'waiting', NULL, NULL, NULL, NULL, NULL,
    now() - interval '5 days', now() - interval '5 days',
    '{"level_bacaan":"pemula"}'::jsonb, '01970000-0000-7000-8000-000000000514'
    ),
    (
    '01970000-0000-7000-8000-000000000862',
    '01970000-0000-7000-8000-000000000302',
    NULL, '', 'Laila Antrean 2', 'laila.wait@eventin.example', '080000000502',
    'waiting', NULL, NULL, NULL, NULL, NULL,
    now() - interval '4 days', now() - interval '4 days',
    '{"level_bacaan":"menengah"}'::jsonb, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000863',
    '01970000-0000-7000-8000-000000000302',
    NULL, '', 'Ilham Ditawari', 'ilham.offer@eventin.example', '080000000503',
    'offered', sha256('proto-waitlist-offer-0863'::bytea),
    now() - interval '2 hours', now() + interval '10 hours', NULL, NULL,
    now() - interval '6 days', now() - interval '2 hours',
    '{"level_bacaan":"lanjutan"}'::jsonb, '01970000-0000-7000-8000-000000000514'
    ),
    (
    '01970000-0000-7000-8000-000000000864',
    '01970000-0000-7000-8000-000000000302',
    NULL, '', 'Maya Kedaluwarsa', 'maya.expired@eventin.example', '080000000504',
    'expired', sha256('proto-waitlist-expired-0864'::bytea),
    now() - interval '3 days', now() - interval '2 days' + interval '12 hours', NULL, NULL,
    now() - interval '7 days', now() - interval '2 days',
    '{"level_bacaan":"pemula"}'::jsonb, NULL
    )
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 16. Penukaran konsumsi via QR / kode manual (000025)
-- =============================================================================
INSERT INTO meal_redemptions (
    id, event_id, registration_id, ticket_id, redeemed_by, redeemed_at,
    portions, method, note
)
VALUES
    ('01970000-0000-7000-8000-000000000881', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000601', '01970000-0000-7000-8000-000000000701', '01970000-0000-7000-8000-000000000053', now() - interval '1 hour', 1, 'qr', 'Menu: nasi_kebuli'),
    ('01970000-0000-7000-8000-000000000882', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000602', '01970000-0000-7000-8000-000000000702', '01970000-0000-7000-8000-000000000054', now() - interval '55 minutes', 1, 'code', 'Menu: nasi_box')
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 17. Relawan & jadwal shift (000026)
-- =============================================================================
INSERT INTO event_volunteers (id, event_id, name, phone, email, role, status, notes)
VALUES
    ('01970000-0000-7000-8000-000000000921', '01970000-0000-7000-8000-000000000301', 'Bagas Relawan', '080000000601', 'bagas.vol@eventin.example', 'Koordinator Parkir', 'active', 'Membawa rompi & HT saluran 2.'),
    ('01970000-0000-7000-8000-000000000922', '01970000-0000-7000-8000-000000000301', 'Dina Relawan', '080000000602', 'dina.vol@eventin.example', 'Meja Konsumsi', 'active', 'Bertugas di pos konsumsi sisi timur.'),
    ('01970000-0000-7000-8000-000000000923', '01970000-0000-7000-8000-000000000301', 'Eko Cadangan', '080000000603', 'eko.vol@eventin.example', 'Usher Aula', 'standby', 'Siaga menggantikan shift bila diperlukan.'),
    ('01970000-0000-7000-8000-000000000924', '01970000-0000-7000-8000-000000000301', 'Fifi Nonaktif', '080000000604', 'fifi.vol@eventin.example', 'Dokumentasi', 'inactive', 'Berhalangan hadir karena tugas luar kota.')
ON CONFLICT DO NOTHING;

INSERT INTO event_volunteer_shifts (id, event_id, volunteer_id, session_id, task, location, starts_at, ends_at, notes)
VALUES
    ('01970000-0000-7000-8000-000000000931', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000921', '01970000-0000-7000-8000-000000000401', 'Pengaturan Parkir & Arah Masuk', 'Halaman Barat', now() + interval '5 days' - interval '30 minutes', now() + interval '5 days' + interval '90 minutes', 'Prioritaskan akses lansia.'),
    ('01970000-0000-7000-8000-000000000932', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000922', '01970000-0000-7000-8000-000000000402', 'Distribusi & Scan QR Konsumsi', 'Pos Konsumsi Timur', now() + interval '5 days' + interval '90 minutes', now() + interval '5 days' + interval '3 hours 30 minutes', 'Pisahkan nasi kebuli dan nasi box.'),
    ('01970000-0000-7000-8000-000000000933', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000923', '01970000-0000-7000-8000-000000000403', 'Siaga Antrean & Tanya Jawab', 'Pendopo Taman Belakang', now() + interval '5 days' + interval '4 hours', now() + interval '5 days' + interval '5 hours', 'Bantu arahkan mikrofon sesi diskusi.')
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 18. Materi acara (000027) — tautan eksternal HTTPS PDF & rekaman
-- =============================================================================
INSERT INTO event_materials (
    id, event_id, title, description, material_type, external_url, file_name, original_name, file_size, sort_order
)
VALUES
    ('01970000-0000-7000-8000-000000000941', '01970000-0000-7000-8000-000000000301', 'Handout Tabligh Akbar (PDF)', 'Ringkasan materi dan dalil pilihan untuk peserta.', 'pdf', 'https://eventin.example/materi/handout-tabligh-akbar.pdf', '', '', 0, 0),
    ('01970000-0000-7000-8000-000000000942', '01970000-0000-7000-8000-000000000301', 'Rekaman Pra-Acara & Teaser', 'Pengantar singkat dari pemateri sebelum kajian dimulai.', 'recording', 'https://eventin.example/rekaman/teaser-tabligh-akbar', '', '', 0, 1),
    ('01970000-0000-7000-8000-000000000943', '01970000-0000-7000-8000-000000000305', 'Slide Daurah Fiqih Shalat', 'Dokumen presentasi lengkap dari daurah yang telah selesai.', 'pdf', 'https://eventin.example/materi/slide-fiqih-shalat.pdf', '', '', 0, 0),
    ('01970000-0000-7000-8000-000000000944', '01970000-0000-7000-8000-000000000314', 'Rekaman Penutup Seri Muamalah', 'Rekaman studi kasus transaksi digital pertemuan ke-4.', 'recording', 'https://eventin.example/rekaman/seri-muamalah-p4', '', '', 0, 0)
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 19. Statistik kunjungan halaman event_page_views realistis (konversi < 100%) (000012)
-- =============================================================================
INSERT INTO event_page_views (event_id, view_date, view_count)
VALUES
    -- Event 301: 6 registrasi vs 185 views (~3.2% konversi)
    ('01970000-0000-7000-8000-000000000301', current_date - 4, 24),
    ('01970000-0000-7000-8000-000000000301', current_date - 3, 39),
    ('01970000-0000-7000-8000-000000000301', current_date - 2, 52),
    ('01970000-0000-7000-8000-000000000301', current_date - 1, 41),
    ('01970000-0000-7000-8000-000000000301', current_date,     29),
    -- Event 302: 4 registrasi vs 96 views (~4.2% konversi)
    ('01970000-0000-7000-8000-000000000302', current_date - 3, 21),
    ('01970000-0000-7000-8000-000000000302', current_date - 2, 34),
    ('01970000-0000-7000-8000-000000000302', current_date - 1, 26),
    ('01970000-0000-7000-8000-000000000302', current_date,     15),
    -- Event 303: 3 registrasi vs 38 views (~7.9% konversi)
    ('01970000-0000-7000-8000-000000000303', current_date - 2, 14),
    ('01970000-0000-7000-8000-000000000303', current_date - 1, 16),
    ('01970000-0000-7000-8000-000000000303', current_date,      8),
    -- Event 305 (closed): 2 registrasi vs 72 views (~2.8% konversi)
    ('01970000-0000-7000-8000-000000000305', current_date - 16, 44),
    ('01970000-0000-7000-8000-000000000305', current_date - 15, 28),
    -- Event seri 311-314: konversi realistis
    ('01970000-0000-7000-8000-000000000311', current_date - 28, 84),
    ('01970000-0000-7000-8000-000000000312', current_date - 21, 71),
    ('01970000-0000-7000-8000-000000000313', current_date - 14, 63),
    ('01970000-0000-7000-8000-000000000314', current_date - 7,  58)
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 20. Templat WhatsApp & Email + antrean email_jobs (pending/sent/failed)
--     (000018, 000019, 000020)
-- =============================================================================
INSERT INTO whatsapp_templates (id, event_id, body, updated_by)
VALUES
    (
    '01970000-0000-7000-8000-000000000951',
    NULL,
    'Assalamu''alaikum {{name}}. Tiket Anda untuk {{event}} ({{time}}) siap digunakan. HTM: {{price}}. Kode manual: {{code}}. Tautan tiket: {{ticket_url}}',
    '01970000-0000-7000-8000-000000000051'
    ),
    (
    '01970000-0000-7000-8000-000000000952',
    '01970000-0000-7000-8000-000000000301',
    'Ahlan wa sahlan {{name}}! Jangan lupa hadir 20 menit lebih awal di {{location}} melalui {{gate}}. HTM: {{price}}. Tiket QR & info konsumsi: {{ticket_url}}',
    '01970000-0000-7000-8000-000000000052'
    )
ON CONFLICT DO NOTHING;

INSERT INTO email_templates (id, event_id, subject, body_html, updated_by)
VALUES
    (
    '01970000-0000-7000-8000-000000000961',
    NULL,
    'Tiket Acara: {{event}}',
    '<p>Assalamu''alaikum {{name}},</p><p>Terima kasih telah mendaftar pada <strong>{{event}}</strong>. HTM: {{price}}. Simpan kode manual <code>{{code}}</code> atau buka tiket QR Anda di {{ticket_url}}.</p>',
    '01970000-0000-7000-8000-000000000051'
    ),
    (
    '01970000-0000-7000-8000-000000000962',
    '01970000-0000-7000-8000-000000000301',
    'Tiket Keluarga & Informasi Gerbang: {{event}}',
    '<p>Assalamu''alaikum {{name}},</p><p>Pendaftaran Anda di <strong>{{event}}</strong> telah terkonfirmasi. HTM: {{price}}. Masuk melalui <strong>{{gate}}</strong> dan tunjukkan QR saat check-in serta pengambilan konsumsi.</p>',
    '01970000-0000-7000-8000-000000000052'
    )
ON CONFLICT DO NOTHING;

INSERT INTO email_jobs (
    id, event_id, registration_id, kind, recipient, subject, payload,
    status, attempts, max_attempts, next_attempt_at, locked_at, sent_at, last_error, idempotency_key
)
VALUES
    (
    '01970000-0000-7000-8000-000000000971',
    '01970000-0000-7000-8000-000000000301',
    '01970000-0000-7000-8000-000000000601',
    'family_tickets',
    'keluarga.hidayat@eventin.example',
    'Tiket Keluarga: Tabligh Akbar & Forum Keluarga (Prototipe)',
    '{"count":2,"group_id":"01970000-0000-7000-8000-000000000901"}'::jsonb,
    'sent', 1, 5, now() - interval '6 days', NULL, now() - interval '6 days', '',
    'proto-job-family-0971'
    ),
    (
    '01970000-0000-7000-8000-000000000972',
    '01970000-0000-7000-8000-000000000301',
    '01970000-0000-7000-8000-000000000603',
    'reminder_h1',
    'dimas.mahasiswa@eventin.example',
    'Pengingat H-1: Tabligh Akbar & Forum Keluarga (Prototipe)',
    '{"event_slug":"tabligh-akbar-keluarga-prototipe"}'::jsonb,
    'pending', 0, 5, now() + interval '4 days', NULL, NULL, '',
    'proto-job-reminder-0972'
    ),
    (
    '01970000-0000-7000-8000-000000000973',
    '01970000-0000-7000-8000-000000000302',
    NULL,
    'waitlist_offer',
    'ilham.offer@eventin.example',
    'Kursi Tersedia! Klaim Tempat Workshop Tahsin',
    '{"waitlist_id":"01970000-0000-7000-8000-000000000863"}'::jsonb,
    'sent', 1, 5, now() - interval '2 hours', NULL, now() - interval '2 hours', '',
    'proto-job-waitlist-0973'
    ),
    (
    '01970000-0000-7000-8000-000000000974',
    '01970000-0000-7000-8000-000000000303',
    '01970000-0000-7000-8000-000000000623',
    'rejection',
    'citra.eksternal@eventin.example',
    'Pemberitahuan Status Pendaftaran Halaqah Privat',
    '{"note":"Maaf, forum ini khusus konsolidasi internal pengurus."}'::jsonb,
    'failed', 5, 5, now() - interval '1 day', NULL, NULL,
    'SMTP sandbox: domain penerima .example tidak dapat dijangkau (simulasi kegagalan).',
    'proto-job-rejection-0974'
    ),
    (
    '01970000-0000-7000-8000-000000000975',
    '01970000-0000-7000-8000-000000000301',
    NULL,
    'announcement',
    'peserta-semua@eventin.example',
    'Pembaruan Akses Parkir Gerbang Barat',
    '{"broadcast":true}'::jsonb,
    'pending', 0, 5, now() + interval '1 hour', NULL, NULL, '',
    'proto-job-announce-0975'
    )
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 21. Sertifikat Kajian Berseri terbit (000028, 000030)
--     Catatan: Bapak Hendri (3/4 = 75%) terbit, Ibu Wulan (email sama, 2/4 = 50%)
--     TIDAK terbit sehingga menguji identitas unik (series_id, email, nama).
-- =============================================================================
INSERT INTO series_certificates (
    id, series_id, email, attendee_name,
    attended_count, total_sessions, attendance_percent,
    certificate_number, issued_at
)
VALUES
    (
    '01970000-0000-7000-8000-000000000981',
    '01970000-0000-7000-8000-000000000501',
    'keluarga.seri@eventin.example',
    'Bapak Hendri Keluarga',
    3, 4, 75,
    'EVN-MUAMALAH-2026-PROTO01',
    now() - interval '2 days'
    ),
    (
    '01970000-0000-7000-8000-000000000982',
    '01970000-0000-7000-8000-000000000501',
    'dewi.seri@eventin.example',
    'Dewi Sartika',
    4, 4, 100,
    'EVN-MUAMALAH-2026-PROTO02',
    now() - interval '2 days'
    ),
    (
    '01970000-0000-7000-8000-000000000983',
    '01970000-0000-7000-8000-000000000501',
    'farhan.seri@eventin.example',
    'Farhan Nugroho',
    3, 4, 75,
    'EVN-MUAMALAH-2026-PROTO03',
    now() - interval '2 days'
    )
ON CONFLICT DO NOTHING;
