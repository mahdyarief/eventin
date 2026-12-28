-- =============================================================================
-- 1. Profil Penyelenggara (000005)
-- =============================================================================
INSERT INTO organizer (singleton, app_name, name, description, contact)
VALUES (
    true,
    'Eventin Prototipe',
    'Masjid Prototipe Al-Falah (Non-Produksi)',
    'Instalasi prototipe lokal berisi data sintetis lengkap untuk menguji seluruh fitur Eventin: multi-sesi, kuota ikhwan/akhwat, registrasi keluarga, formulir dinamis, RSVP, waitlist FIFO, acara privat, konsumsi QR, check-in/out, relawan, materi, template, dan kajian berseri.',
    'prototipe-panitia@eventin.example'
)
ON CONFLICT (singleton) DO NOTHING;

-- =============================================================================
-- 2. Kategori (000001)
-- =============================================================================
INSERT INTO categories (id, name)
VALUES
    ('01970000-0000-7000-8000-000000000011', 'Fiqih & Ibadah'),
    ('01970000-0000-7000-8000-000000000012', 'Sirah & Sejarah'),
    ('01970000-0000-7000-8000-000000000013', 'Keluarga & Parenting'),
    ('01970000-0000-7000-8000-000000000014', 'Tahsin & Al-Quran'),
    ('01970000-0000-7000-8000-000000000015', 'Muamalah & Wakaf')
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 3. Akun Panitia/Petugas Sintetis pada tabel mirror users (000002, 000003)
--    Catatan: tidak membuat kredensial login di skema authula.
-- =============================================================================
INSERT INTO users (id, name, email, role)
VALUES
    ('01970000-0000-7000-8000-000000000051', 'Admin Prototipe', 'admin.prototipe@eventin.example', 'super_user'),
    ('01970000-0000-7000-8000-000000000052', 'Manajer Acara Prototipe', 'manajer.prototipe@eventin.example', 'user'),
    ('01970000-0000-7000-8000-000000000053', 'Petugas Gerbang Ikhwan', 'petugas.ikhwan@eventin.example', 'user'),
    ('01970000-0000-7000-8000-000000000054', 'Petugas Gerbang Akhwat', 'petugas.akhwat@eventin.example', 'user')
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 4. Pemateri & Lokasi dengan tautan Google Maps (000010)
-- =============================================================================
INSERT INTO speakers (id, name, title, bio)
VALUES
    (
    '01970000-0000-7000-8000-000000000101',
    'Ustadz Hendra Al-Falah, Lc., M.Ag.',
    'Pemateri Fiqih Muamalah (Sintetis)',
    'Profil pemateri sintetis untuk pengujian kajian umum dan kajian berseri fiqih muamalah.'
    ),
    (
    '01970000-0000-7000-8000-000000000102',
    'Ustadzah Nadia Rahma, M.Pd.',
    'Pemateri Kajian Keluarga (Sintetis)',
    'Profil pemateri sintetis untuk pengujian sesi keluarga dan area akhwat.'
    ),
    (
    '01970000-0000-7000-8000-000000000103',
    'Ustadz Tariq Pratama, Al-Hafizh',
    'Pengampu Tahsin Al-Quran (Sintetis)',
    'Profil pemateri sintetis untuk pengujian workshop kuota penuh dan waitlist FIFO.'
    ),
    (
    '01970000-0000-7000-8000-000000000104',
    'Dr. Salman Wijaya, M.E.I.',
    'Praktisi Wakaf & Ekonomi Syariah (Sintetis)',
    'Profil pemateri sintetis untuk pengujian seminar draft dan kajian privat.'
    )
ON CONFLICT DO NOTHING;

INSERT INTO locations (id, name, address, default_gate, maps_url)
VALUES
    (
    '01970000-0000-7000-8000-000000000201',
    'Aula Utama Masjid Prototipe Al-Falah',
    'Jl. Prototipe Raya No. 1, Kebayoran Baru, Jakarta Selatan',
    'Gerbang Utama',
    'https://maps.google.com/?q=-6.244203,106.800547'
    ),
    (
    '01970000-0000-7000-8000-000000000202',
    'Ruang Kelas Tahsin Lantai 2',
    'Jl. Prototipe Raya No. 1 Lt. 2, Kebayoran Baru, Jakarta Selatan',
    'Gerbang Timur',
    'https://maps.google.com/?q=-6.244350,106.800710'
    ),
    (
    '01970000-0000-7000-8000-000000000203',
    'Pendopo Taman Belakang',
    'Jl. Prototipe Raya No. 1 Area Timur, Jakarta Selatan',
    'Gerbang Selatan',
    'https://maps.google.com/?q=-6.244500,106.800820'
    )
ON CONFLICT DO NOTHING;
