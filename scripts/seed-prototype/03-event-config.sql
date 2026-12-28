-- =============================================================================
-- 6. Multi-sesi rundown dengan gerbang & kuota berbeda (000008, 000014)
-- =============================================================================
INSERT INTO event_sessions (id, event_id, title, starts_at, ends_at, location, speaker, sort_order, capacity, gate)
VALUES
    (
    '01970000-0000-7000-8000-000000000401',
    '01970000-0000-7000-8000-000000000301',
    'Sesi 1: Ba''da Subuh — Fondasi Keluarga',
    now() + interval '5 days',
    now() + interval '5 days' + interval '90 minutes',
    'Aula Utama Masjid Prototipe Al-Falah',
    'Ustadz Hendra Al-Falah, Lc., M.Ag.',
    0, 50, 'Gerbang Ikhwan (Barat)'
    ),
    (
    '01970000-0000-7000-8000-000000000402',
    '01970000-0000-7000-8000-000000000301',
    'Sesi 2: Dhuha — Komunikasi Pasangan & Anak',
    now() + interval '5 days' + interval '2 hours',
    now() + interval '5 days' + interval '3 hours 30 minutes',
    'Aula Utama Masjid Prototipe Al-Falah',
    'Ustadzah Nadia Rahma, M.Pd.',
    1, 45, 'Gerbang Akhwat (Timur)'
    ),
    (
    '01970000-0000-7000-8000-000000000403',
    '01970000-0000-7000-8000-000000000301',
    'Sesi 3: Tanya Jawab & Penutupan',
    now() + interval '5 days' + interval '4 hours',
    now() + interval '5 days' + interval '5 hours',
    'Pendopo Taman Belakang',
    'Ustadz Hendra Al-Falah, Lc., M.Ag.',
    2, 25, 'Gerbang Selatan'
    ),
    (
    '01970000-0000-7000-8000-000000000404',
    '01970000-0000-7000-8000-000000000305',
    'Sesi Pagi: Teori & Rukun Shalat',
    now() - interval '15 days',
    now() - interval '15 days' + interval '2 hours',
    'Aula Utama Masjid Prototipe Al-Falah',
    'Ustadz Hendra Al-Falah, Lc., M.Ag.',
    0, 60, 'Gerbang Utama'
    ),
    (
    '01970000-0000-7000-8000-000000000405',
    '01970000-0000-7000-8000-000000000305',
    'Sesi Siang: Praktik & Koreksi Bacaan',
    now() - interval '15 days' + interval '3 hours',
    now() - interval '15 days' + interval '5 hours',
    'Aula Utama Masjid Prototipe Al-Falah',
    'Ustadz Tariq Pratama, Al-Hafizh',
    1, 40, 'Gerbang Utama'
    )
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 7. Formulir dinamis bersyarat show_if & eligibility (000009)
-- =============================================================================
INSERT INTO event_form_fields (
    id, event_id, field_key, label, field_type, required,
    placeholder, help_text, options, show_if, eligibility, sort_order
)
VALUES
    (
    '01970000-0000-7000-8000-000000000451',
    '01970000-0000-7000-8000-000000000301',
    'status_peserta',
    'Status Peserta',
    'select',
    true,
    'Pilih status',
    'Digunakan untuk menyesuaikan kebutuhan ruangan dan pendampingan.',
    '["umum","mahasiswa","relawan"]'::jsonb,
    NULL,
    NULL,
    0
    ),
    (
    '01970000-0000-7000-8000-000000000452',
    '01970000-0000-7000-8000-000000000301',
    'nama_kampus',
    'Asal Kampus / Komunitas',
    'text',
    false,
    'Contoh: Universitas Contoh',
    'Tampil hanya bila status peserta adalah mahasiswa.',
    '[]'::jsonb,
    '{"field_key":"status_peserta","operator":"eq","value":"mahasiswa"}'::jsonb,
    NULL,
    1
    ),
    (
    '01970000-0000-7000-8000-000000000453',
    '01970000-0000-7000-8000-000000000301',
    'bawa_anak',
    'Membawa Anak?',
    'yesno',
    true,
    '',
    'Membantu panitia menyiapkan ruang bermain anak.',
    '[]'::jsonb,
    NULL,
    NULL,
    2
    ),
    (
    '01970000-0000-7000-8000-000000000454',
    '01970000-0000-7000-8000-000000000301',
    'jumlah_anak',
    'Jumlah Anak yang Ikut',
    'number',
    false,
    '1',
    'Tampil hanya bila memilih Ya pada pertanyaan membawa anak.',
    '[]'::jsonb,
    '{"field_key":"bawa_anak","operator":"eq","value":"yes"}'::jsonb,
    NULL,
    3
    ),
    (
    '01970000-0000-7000-8000-000000000455',
    '01970000-0000-7000-8000-000000000301',
    'pilihan_menu',
    'Pilihan Menu Konsumsi',
    'radio',
    true,
    '',
    'Terhubung ke fitur konsumsi QR.',
    '["nasi_kebuli","nasi_box","tanpa_makan"]'::jsonb,
    NULL,
    NULL,
    4
    ),
    (
    '01970000-0000-7000-8000-000000000456',
    '01970000-0000-7000-8000-000000000301',
    'usia',
    'Usia (tahun)',
    'number',
    true,
    '25',
    'Syarat minimal usia peserta utama 12 tahun.',
    '[]'::jsonb,
    NULL,
    '{"operator":"min","number":12,"message":"Usia minimal peserta utama adalah 12 tahun."}'::jsonb,
    5
    ),
    (
    '01970000-0000-7000-8000-000000000457',
    '01970000-0000-7000-8000-000000000302',
    'level_bacaan',
    'Level Bacaan Saat Ini',
    'select',
    true,
    'Pilih level',
    'Untuk pembagian kelompok talaqqi.',
    '["pemula","menengah","lanjutan"]'::jsonb,
    NULL,
    NULL,
    0
    ),
    (
    '01970000-0000-7000-8000-000000000458',
    '01970000-0000-7000-8000-000000000303',
    'alasan_hadir',
    'Tujuan Mengikuti Halaqah',
    'textarea',
    true,
    'Tuliskan singkat kebutuhan atau peran Anda...',
    'Ditinjau oleh panitia saat proses persetujuan.',
    '[]'::jsonb,
    NULL,
    NULL,
    0
    )
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 8. Penugasan panitia per gerbang/sesi (000004, 000022)
-- =============================================================================
INSERT INTO event_staff (event_id, user_id, role, assigned_gate, assigned_session_id)
VALUES
    ('01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000052', 'manager', 'Gerbang Utama', NULL),
    ('01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000053', 'staff', 'Gerbang Ikhwan (Barat)', '01970000-0000-7000-8000-000000000401'),
    ('01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000054', 'staff', 'Gerbang Akhwat (Timur)', '01970000-0000-7000-8000-000000000402'),
    ('01970000-0000-7000-8000-000000000302', '01970000-0000-7000-8000-000000000052', 'manager', 'Gerbang Timur', NULL),
    ('01970000-0000-7000-8000-000000000303', '01970000-0000-7000-8000-000000000052', 'manager', 'Gerbang Timur', NULL),
    ('01970000-0000-7000-8000-000000000305', '01970000-0000-7000-8000-000000000053', 'staff', 'Gerbang Utama', '01970000-0000-7000-8000-000000000404')
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 9. Kode undangan acara privat & waitlist (000017)
-- =============================================================================
INSERT INTO event_invites (
    id, event_id, label, code, token_hash, max_uses, used_count,
    expires_at, revoked_at, created_by
)
VALUES
    (
    '01970000-0000-7000-8000-000000000511',
    '01970000-0000-7000-8000-000000000303',
    'Undangan Pengurus Inti',
    'PROTO-INTI01',
    sha256('proto-invite-token-001'::bytea),
    10, 2,
    now() + interval '10 days', NULL,
    '01970000-0000-7000-8000-000000000052'
    ),
    (
    '01970000-0000-7000-8000-000000000512',
    '01970000-0000-7000-8000-000000000303',
    'Undangan Tamu VIP (Terpakai Penuh)',
    'PROTO-VIP002',
    sha256('proto-invite-token-002'::bytea),
    1, 1,
    now() + interval '10 days', NULL,
    '01970000-0000-7000-8000-000000000052'
    ),
    (
    '01970000-0000-7000-8000-000000000513',
    '01970000-0000-7000-8000-000000000303',
    'Undangan Lama (Dicabut)',
    'PROTO-OLD003',
    sha256('proto-invite-token-003'::bytea),
    5, 0,
    now() - interval '1 day', now() - interval '2 days',
    '01970000-0000-7000-8000-000000000052'
    ),
    (
    '01970000-0000-7000-8000-000000000514',
    '01970000-0000-7000-8000-000000000302',
    'Prioritas Waitlist Alumni',
    'PROTO-WLIST1',
    sha256('proto-invite-token-004'::bytea),
    5, 0,
    now() + interval '7 days', NULL,
    '01970000-0000-7000-8000-000000000052'
    )
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 10. Kajian Berseri (000028) — 4 Pertemuan Fiqih Muamalah
-- =============================================================================
INSERT INTO event_series (
    id, slug, title, description,
    certificate_threshold_percent, certificate_enabled,
    certificate_signer_name, certificate_signer_title, theme_color
)
VALUES (
    '01970000-0000-7000-8000-000000000501',
    'seri-fiqih-muamalah-prototipe',
    'Kajian Berseri Fiqih Muamalah (Prototipe)',
    'Seri 4 pertemuan fiqih muamalah lengkap untuk menguji perhitungan kehadiran lintas acara, identitas keluarga dengan email sama (migrasi 000030), dan penerbitan sertifikat (ambang 75% / minimal 3 dari 4 pertemuan).',
    75, true,
    'Ketua Takmir Prototipe', 'Masjid Prototipe Al-Falah', '#0369a1'
)
ON CONFLICT DO NOTHING;

INSERT INTO event_series_items (series_id, event_id, position)
VALUES
    ('01970000-0000-7000-8000-000000000501', '01970000-0000-7000-8000-000000000311', 1),
    ('01970000-0000-7000-8000-000000000501', '01970000-0000-7000-8000-000000000312', 2),
    ('01970000-0000-7000-8000-000000000501', '01970000-0000-7000-8000-000000000313', 3),
    ('01970000-0000-7000-8000-000000000501', '01970000-0000-7000-8000-000000000314', 4)
ON CONFLICT DO NOTHING;
