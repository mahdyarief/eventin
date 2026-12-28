-- Data contoh sintetis (NON-PRODUKSI) untuk pengujian lokal dan demo Eventin v1.0.
-- Seluruh nama, email (.example), nomor WhatsApp (0800-0000-*), dan hash tiket
-- bersifat fiktif. JANGAN jalankan di database produksi.
--
-- Penggunaan:
--   psql "$DATABASE_URL" -v ON_ERROR_STOP=1 -f scripts/seed-demo.sql
--
-- Bersifat idempoten: aman dijalankan berulang kali dengan UUID deterministik.

BEGIN;

-- 1. Profil penyelenggara demo (hanya mengisi jika belum ada).
INSERT INTO organizer (singleton, app_name, name, description, contact)
VALUES (
    true,
    'Eventin Demo',
    'Masjid Contoh Al-Hidayah (Demo)',
    'Instalasi demo lokal untuk menguji registrasi kajian, keluarga, konsumsi, seri kajian, dan check-in QR.',
    'demo-panitia@eventin.example'
)
ON CONFLICT (singleton) DO NOTHING;

-- 2. Pemateri dan lokasi sintetis.
INSERT INTO speakers (id, name, title, bio)
VALUES
    (
        '01960000-0000-7000-8000-000000000101',
        'Ustadz Fulan Al-Demo, Lc.',
        'Pemateri Fiqih Ibadah (Sintetis)',
        'Profil pemateri fiktif untuk pengujian direktori dan halaman acara.'
    ),
    (
        '01960000-0000-7000-8000-000000000102',
        'Ustadzah Fulanah Demo, M.Pd.',
        'Pemateri Kajian Keluarga (Sintetis)',
        'Profil pemateri fiktif untuk pengujian kajian keluarga dan area akhwat.'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO locations (id, name, address, default_gate, maps_url)
VALUES
    (
        '01960000-0000-7000-8000-000000000201',
        'Aula Utama Masjid Contoh',
        'Jl. Contoh Raya No. 10, Jakarta Selatan',
        'Gerbang Utama',
        'https://maps.example.com/aula-utama'
    ),
    (
        '01960000-0000-7000-8000-000000000202',
        'Ruang Serbaguna Lantai 2',
        'Jl. Contoh Raya No. 10 Lt. 2, Jakarta Selatan',
        'Gerbang Timur',
        'https://maps.example.com/serbaguna-lt2'
    )
ON CONFLICT (id) DO NOTHING;

-- 3. Acara demo utama: terbuka, keluarga aktif, kuota area & konsumsi aktif.
INSERT INTO events (
    id, slug, title, speaker, speaker_id, location, location_id, gate,
    starts_at, timezone, registration_opens_at, registration_closes_at,
    capacity, status, description_html,
    allow_family_registration, max_tickets_per_contact,
    enable_area_quota, ikhwan_capacity, akhwat_capacity, ikhwan_gate, akhwat_gate,
    is_series,
    consumption_enabled, consumption_portions_per_person, consumption_note
)
VALUES
    (
        '01960000-0000-7000-8000-000000000301',
        'kajian-demo-keluarga',
        'Kajian Keluarga Bahagia (Data Demo)',
        'Ustadz Fulan Al-Demo, Lc.',
        '01960000-0000-7000-8000-000000000101',
        'Aula Utama Masjid Contoh',
        '01960000-0000-7000-8000-000000000201',
        'Gerbang Utama',
        now() + interval '7 days',
        'Asia/Jakarta',
        now() - interval '7 days',
        now() + interval '6 days',
        120,
        'published',
        '<p>Acara sintetis untuk pengujian registrasi keluarga, kuota area ikhwan/akhwat, dan konsumsi.</p>',
        true, 5,
        true, 60, 60, 'Gerbang Ikhwan (Barat)', 'Gerbang Akhwat (Timur)',
        false,
        true, 1, 'Snack box pagi (data demo).'
    ),
    (
        '01960000-0000-7000-8000-000000000302',
        'uji-beban-kuota-terakhir',
        'Uji Beban: Perebutan Kuota Terakhir',
        'Ustadz Fulan Al-Demo, Lc.',
        '01960000-0000-7000-8000-000000000101',
        'Ruang Serbaguna Lantai 2',
        '01960000-0000-7000-8000-000000000202',
        'Gerbang Timur',
        now() + interval '14 days',
        'Asia/Jakarta',
        now() - interval '1 day',
        now() + interval '13 days',
        1,
        'published',
        '<p>Acara berkuota 1 untuk menguji skenario perebutan kuota terakhir secara serentak.</p>',
        false, 1,
        false, NULL, NULL, '', '',
        false,
        false, 1, ''
    ),
    (
        '01960000-0000-7000-8000-000000000303',
        'kajian-demo-seri-1',
        'Kajian Berseri Sirah: Pertemuan 1 (Demo)',
        'Ustadzah Fulanah Demo, M.Pd.',
        '01960000-0000-7000-8000-000000000102',
        'Aula Utama Masjid Contoh',
        '01960000-0000-7000-8000-000000000201',
        'Gerbang Utama',
        now() + interval '21 days',
        'Asia/Jakarta',
        now() - interval '2 days',
        now() + interval '20 days',
        80,
        'published',
        '<p>Pertemuan pertama dari kajian berseri demo untuk pengujian sertifikat.</p>',
        false, 1,
        false, NULL, NULL, '', '',
        true,
        false, 1, ''
    )
ON CONFLICT (id) DO NOTHING;

-- 4. Sesi untuk acara kajian keluarga demo.
INSERT INTO event_sessions (id, event_id, title, starts_at, ends_at, location, speaker, sort_order, capacity, gate)
VALUES
    (
        '01960000-0000-7000-8000-000000000401',
        '01960000-0000-7000-8000-000000000301',
        'Sesi 1: Ba''da Subuh',
        now() + interval '7 days',
        now() + interval '7 days' + interval '90 minutes',
        'Aula Utama Masjid Contoh',
        'Ustadz Fulan Al-Demo, Lc.',
        0, 60, 'Gerbang Utama'
    ),
    (
        '01960000-0000-7000-8000-000000000402',
        '01960000-0000-7000-8000-000000000301',
        'Sesi 2: Dhuha & Tanya Jawab',
        now() + interval '7 days' + interval '2 hours',
        now() + interval '7 days' + interval '4 hours',
        'Aula Utama Masjid Contoh',
        'Ustadzah Fulanah Demo, M.Pd.',
        1, 60, 'Gerbang Utama'
    )
ON CONFLICT (id) DO NOTHING;

-- 5. Contoh kajian berseri.
INSERT INTO event_series (
    id, slug, title, description,
    certificate_threshold_percent, certificate_enabled,
    certificate_signer_name, certificate_signer_title
)
VALUES (
    '01960000-0000-7000-8000-000000000501',
    'seri-sirah-demo',
    'Seri Sirah Nabawiyah (Demo)',
    'Seri kajian contoh untuk pengujian perhitungan kehadiran dan sertifikat.',
    75, true,
    'Ketua Takmir Contoh', 'Masjid Contoh Al-Hidayah'
)
ON CONFLICT (id) DO NOTHING;

INSERT INTO event_series_items (series_id, event_id, position)
VALUES (
    '01960000-0000-7000-8000-000000000501',
    '01960000-0000-7000-8000-000000000303',
    1
)
ON CONFLICT (series_id, event_id) DO NOTHING;

-- 6. Registrasi & tiket sintetis (token_hash/code_hash berupa digest SHA-256 fiktif).
INSERT INTO registrations (id, event_id, name, email, phone, session_id, area, gate)
VALUES
    (
        '01960000-0000-7000-8000-000000000601',
        '01960000-0000-7000-8000-000000000301',
        'Ahmad Contoh',
        'ahmad.demo@eventin.example',
        '080000000001',
        '01960000-0000-7000-8000-000000000401',
        'ikhwan',
        'Gerbang Ikhwan (Barat)'
    ),
    (
        '01960000-0000-7000-8000-000000000602',
        '01960000-0000-7000-8000-000000000301',
        'Fatimah Contoh',
        'fatimah.demo@eventin.example',
        '080000000002',
        '01960000-0000-7000-8000-000000000402',
        'akhwat',
        'Gerbang Akhwat (Timur)'
    ),
    (
        '01960000-0000-7000-8000-000000000603',
        '01960000-0000-7000-8000-000000000303',
        'Budi Sintetis',
        'budi.demo@eventin.example',
        '080000000003',
        NULL,
        '',
        'Gerbang Utama'
    )
ON CONFLICT (id) DO NOTHING;

INSERT INTO tickets (id, registration_id, token_hash, code_hash)
VALUES
    (
        '01960000-0000-7000-8000-000000000701',
        '01960000-0000-7000-8000-000000000601',
        sha256('demo-token-eventin-0001'::bytea),
        sha256('DEMOCODE0001'::bytea)
    ),
    (
        '01960000-0000-7000-8000-000000000702',
        '01960000-0000-7000-8000-000000000602',
        sha256('demo-token-eventin-0002'::bytea),
        sha256('DEMOCODE0002'::bytea)
    ),
    (
        '01960000-0000-7000-8000-000000000703',
        '01960000-0000-7000-8000-000000000603',
        sha256('demo-token-eventin-0003'::bytea),
        sha256('DEMOCODE0003'::bytea)
    )
ON CONFLICT (id) DO NOTHING;

COMMIT;
