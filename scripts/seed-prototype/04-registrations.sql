-- =============================================================================
-- 11. Registrasi tunggal, keluarga campuran Ikhwan+Akhwat, RSVP, approval,
--     dan peserta Kajian Berseri (000004, 000009, 000013, 000014, 000015, 000017)
-- =============================================================================
INSERT INTO registrations (
    id, event_id, name, email, phone, created_at,
    answers, registration_group_id, session_id, area, gate,
    rsvp_status, rsvp_updated_at, cancelled_at,
    approval_status, approval_note, approved_at, approved_by, rejected_at, invite_id
)
VALUES
    -- Event 301: Keluarga campuran Ikhwan + Akhwat (email sama, group_id sama)
    (
    '01970000-0000-7000-8000-000000000601',
    '01970000-0000-7000-8000-000000000301',
    'Raka Hidayat (Keluarga)',
    'keluarga.hidayat@eventin.example',
    '080000000101',
    now() - interval '6 days',
    '{"status_peserta":"umum","bawa_anak":"yes","jumlah_anak":2,"pilihan_menu":"nasi_kebuli","usia":34}'::jsonb,
    '01970000-0000-7000-8000-000000000901',
    '01970000-0000-7000-8000-000000000401',
    'ikhwan', 'Gerbang Ikhwan (Barat)',
    'attending', now() - interval '2 days', NULL,
    'approved', '', now() - interval '6 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000602',
    '01970000-0000-7000-8000-000000000301',
    'Sari Hidayat (Keluarga)',
    'keluarga.hidayat@eventin.example',
    '080000000101',
    now() - interval '6 days',
    '{"status_peserta":"umum","bawa_anak":"yes","jumlah_anak":2,"pilihan_menu":"nasi_box","usia":31}'::jsonb,
    '01970000-0000-7000-8000-000000000901',
    '01970000-0000-7000-8000-000000000402',
    'akhwat', 'Gerbang Akhwat (Timur)',
    'attending', now() - interval '2 days', NULL,
    'approved', '', now() - interval '6 days', NULL, NULL, NULL
    ),
    -- Event 301: Registrasi tunggal mahasiswa (memicu field show_if nama_kampus) — checked_out & reentry
    (
    '01970000-0000-7000-8000-000000000603',
    '01970000-0000-7000-8000-000000000301',
    'Dimas Mahasiswa',
    'dimas.mahasiswa@eventin.example',
    '080000000103',
    now() - interval '5 days',
    '{"status_peserta":"mahasiswa","nama_kampus":"Universitas Contoh Jakarta","bawa_anak":"no","pilihan_menu":"nasi_box","usia":21}'::jsonb,
    NULL,
    '01970000-0000-7000-8000-000000000401',
    'ikhwan', 'Gerbang Ikhwan (Barat)',
    'attending', now() - interval '1 day', NULL,
    'approved', '', now() - interval '5 days', NULL, NULL, NULL
    ),
    -- Event 301: RSVP pending
    (
    '01970000-0000-7000-8000-000000000604',
    '01970000-0000-7000-8000-000000000301',
    'Nisa Rahmawati',
    'nisa.rahma@eventin.example',
    '080000000104',
    now() - interval '4 days',
    '{"status_peserta":"umum","bawa_anak":"no","pilihan_menu":"nasi_kebuli","usia":27}'::jsonb,
    NULL,
    '01970000-0000-7000-8000-000000000402',
    'akhwat', 'Gerbang Akhwat (Timur)',
    'pending', NULL, NULL,
    'approved', '', now() - interval '4 days', NULL, NULL, NULL
    ),
    -- Event 301: RSVP not_attending (declined) + dibatalkan mandiri
    (
    '01970000-0000-7000-8000-000000000605',
    '01970000-0000-7000-8000-000000000301',
    'Yusuf Saputra',
    'yusuf.saputra@eventin.example',
    '080000000105',
    now() - interval '4 days',
    '{"status_peserta":"relawan","bawa_anak":"no","pilihan_menu":"tanpa_makan","usia":29}'::jsonb,
    NULL,
    '01970000-0000-7000-8000-000000000403',
    'ikhwan', 'Gerbang Selatan',
    'not_attending', now() - interval '1 day', now() - interval '1 day',
    'approved', '', now() - interval '4 days', NULL, NULL, NULL
    ),
    -- Event 301: Check-in dikoreksi (undone)
    (
    '01970000-0000-7000-8000-000000000606',
    '01970000-0000-7000-8000-000000000301',
    'Aisyah Putri',
    'aisyah.putri@eventin.example',
    '080000000106',
    now() - interval '3 days',
    '{"status_peserta":"mahasiswa","nama_kampus":"Institut Contoh Bandung","bawa_anak":"no","pilihan_menu":"nasi_box","usia":22}'::jsonb,
    NULL,
    '01970000-0000-7000-8000-000000000402',
    'akhwat', 'Gerbang Akhwat (Timur)',
    'attending', now() - interval '1 day', NULL,
    'approved', '', now() - interval '3 days', NULL, NULL, NULL
    ),

    -- Event 302: Workshop Tahsin Penuh (4/4 kuota terisi)
    (
    '01970000-0000-7000-8000-000000000611',
    '01970000-0000-7000-8000-000000000302',
    'Hafidz Kurniawan',
    'hafidz.k@eventin.example',
    '080000000201',
    now() - interval '8 days',
    '{"level_bacaan":"lanjutan"}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'attending', now() - interval '3 days', NULL,
    'approved', '', now() - interval '8 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000612',
    '01970000-0000-7000-8000-000000000302',
    'Rina Melati',
    'rina.m@eventin.example',
    '080000000202',
    now() - interval '8 days',
    '{"level_bacaan":"menengah"}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'attending', now() - interval '3 days', NULL,
    'approved', '', now() - interval '8 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000613',
    '01970000-0000-7000-8000-000000000302',
    'Fajar Ramadhan',
    'fajar.r@eventin.example',
    '080000000203',
    now() - interval '7 days',
    '{"level_bacaan":"pemula"}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'pending', NULL, NULL,
    'approved', '', now() - interval '7 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000614',
    '01970000-0000-7000-8000-000000000302',
    'Zahra Amelia',
    'zahra.a@eventin.example',
    '080000000204',
    now() - interval '7 days',
    '{"level_bacaan":"menengah"}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'attending', now() - interval '2 days', NULL,
    'approved', '', now() - interval '7 days', NULL, NULL, NULL
    ),

    -- Event 303: Privat + Approval (approved, pending, rejected)
    (
    '01970000-0000-7000-8000-000000000621',
    '01970000-0000-7000-8000-000000000303',
    'Arif Pengurus',
    'arif.pengurus@eventin.example',
    '080000000301',
    now() - interval '5 days',
    '{"alasan_hadir":"Koordinasi program kajian semester depan."}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'attending', now() - interval '2 days', NULL,
    'approved', 'Terverifikasi sebagai pengurus divisi acara.', now() - interval '4 days',
    '01970000-0000-7000-8000-000000000052', NULL, '01970000-0000-7000-8000-000000000511'
    ),
    (
    '01970000-0000-7000-8000-000000000622',
    '01970000-0000-7000-8000-000000000303',
    'Bima Calon Tamu',
    'bima.tamu@eventin.example',
    '080000000302',
    now() - interval '2 days',
    '{"alasan_hadir":"Ingin berdiskusi mengenai kolaborasi pemuda."}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'pending', NULL, NULL,
    'pending', '', NULL, NULL, NULL, '01970000-0000-7000-8000-000000000511'
    ),
    (
    '01970000-0000-7000-8000-000000000623',
    '01970000-0000-7000-8000-000000000303',
    'Citra Eksternal',
    'citra.eksternal@eventin.example',
    '080000000303',
    now() - interval '3 days',
    '{"alasan_hadir":"Mengajukan penawaran promosi komersial."}'::jsonb,
    NULL, NULL, '', 'Gerbang Timur',
    'pending', NULL, now() - interval '2 days',
    'rejected', 'Maaf, forum ini khusus konsolidasi internal pengurus.', NULL,
    '01970000-0000-7000-8000-000000000052', now() - interval '2 days', '01970000-0000-7000-8000-000000000512'
    ),

    -- Event 305: Closed event historical registration
    (
    '01970000-0000-7000-8000-000000000631',
    '01970000-0000-7000-8000-000000000305',
    'Umar Santoso',
    'umar.santoso@eventin.example',
    '080000000351',
    now() - interval '20 days',
    '{}'::jsonb,
    NULL, '01970000-0000-7000-8000-000000000404', '', 'Gerbang Utama',
    'attending', now() - interval '17 days', NULL,
    'approved', '', now() - interval '20 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000632',
    '01970000-0000-7000-8000-000000000305',
    'Salma Lestari',
    'salma.lestari@eventin.example',
    '080000000352',
    now() - interval '19 days',
    '{}'::jsonb,
    NULL, '01970000-0000-7000-8000-000000000405', '', 'Gerbang Utama',
    'attending', now() - interval '16 days', NULL,
    'approved', '', now() - interval '19 days', NULL, NULL, NULL
    ),

    -- Event 311-314: Kajian Berseri (4 pertemuan)
    -- Keluarga email sama (keluarga.seri@eventin.example):
    --   Bapak Hendri (hadir P1, P2, P3 = 3/4 = 75% -> BERHAK sertifikat & TERBIT)
    --   Ibu Wulan    (hadir P1, P2     = 2/4 = 50% -> BELUM BERHAK sertifikat)
    (
    '01970000-0000-7000-8000-000000000641', '01970000-0000-7000-8000-000000000311',
    'Bapak Hendri Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '35 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000911', NULL, '', 'Gerbang Utama',
    'attending', now() - interval '30 days', NULL, 'approved', '', now() - interval '35 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000642', '01970000-0000-7000-8000-000000000311',
    'Ibu Wulan Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '35 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000911', NULL, '', 'Gerbang Utama',
    'attending', now() - interval '30 days', NULL, 'approved', '', now() - interval '35 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000643', '01970000-0000-7000-8000-000000000312',
    'Bapak Hendri Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '28 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000912', NULL, '', 'Gerbang Utama',
    'attending', now() - interval '23 days', NULL, 'approved', '', now() - interval '28 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000644', '01970000-0000-7000-8000-000000000312',
    'Ibu Wulan Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '28 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000912', NULL, '', 'Gerbang Utama',
    'attending', now() - interval '23 days', NULL, 'approved', '', now() - interval '28 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000645', '01970000-0000-7000-8000-000000000313',
    'Bapak Hendri Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '21 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000913', NULL, '', 'Gerbang Utama',
    'attending', now() - interval '16 days', NULL, 'approved', '', now() - interval '21 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000646', '01970000-0000-7000-8000-000000000313',
    'Ibu Wulan Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '21 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000913', NULL, '', 'Gerbang Utama',
    'not_attending', now() - interval '15 days', NULL, 'approved', '', now() - interval '21 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000647', '01970000-0000-7000-8000-000000000314',
    'Bapak Hendri Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '14 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000914', NULL, '', 'Gerbang Utama',
    'pending', NULL, NULL, 'approved', '', now() - interval '14 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000648', '01970000-0000-7000-8000-000000000314',
    'Ibu Wulan Keluarga', 'keluarga.seri@eventin.example', '080000000401', now() - interval '14 days',
    '{}'::jsonb, '01970000-0000-7000-8000-000000000914', NULL, '', 'Gerbang Utama',
    'pending', NULL, NULL, 'approved', '', now() - interval '14 days', NULL, NULL, NULL
    ),

    -- Peserta biasa 1: Dewi (hadir 4/4 = 100% -> BERHAK & TERBIT)
    (
    '01970000-0000-7000-8000-000000000651', '01970000-0000-7000-8000-000000000311',
    'Dewi Sartika', 'dewi.seri@eventin.example', '080000000402', now() - interval '35 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '30 days', NULL, 'approved', '', now() - interval '35 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000652', '01970000-0000-7000-8000-000000000312',
    'Dewi Sartika', 'dewi.seri@eventin.example', '080000000402', now() - interval '28 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '23 days', NULL, 'approved', '', now() - interval '28 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000653', '01970000-0000-7000-8000-000000000313',
    'Dewi Sartika', 'dewi.seri@eventin.example', '080000000402', now() - interval '21 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '16 days', NULL, 'approved', '', now() - interval '21 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000654', '01970000-0000-7000-8000-000000000314',
    'Dewi Sartika', 'dewi.seri@eventin.example', '080000000402', now() - interval '14 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '9 days', NULL, 'approved', '', now() - interval '14 days', NULL, NULL, NULL
    ),

    -- Peserta biasa 2: Farhan (hadir 3/4 = 75% -> BERHAK & TERBIT)
    (
    '01970000-0000-7000-8000-000000000661', '01970000-0000-7000-8000-000000000311',
    'Farhan Nugroho', 'farhan.seri@eventin.example', '080000000403', now() - interval '35 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '30 days', NULL, 'approved', '', now() - interval '35 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000662', '01970000-0000-7000-8000-000000000312',
    'Farhan Nugroho', 'farhan.seri@eventin.example', '080000000403', now() - interval '28 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '23 days', NULL, 'approved', '', now() - interval '28 days', NULL, NULL, NULL
    ),
    (
    '01970000-0000-7000-8000-000000000664', '01970000-0000-7000-8000-000000000314',
    'Farhan Nugroho', 'farhan.seri@eventin.example', '080000000403', now() - interval '14 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '9 days', NULL, 'approved', '', now() - interval '14 days', NULL, NULL, NULL
    ),

    -- Peserta biasa 3: Gilang (hadir 1/4 = 25% -> BELUM BERHAK)
    (
    '01970000-0000-7000-8000-000000000671', '01970000-0000-7000-8000-000000000311',
    'Gilang Pratama', 'gilang.seri@eventin.example', '080000000404', now() - interval '35 days',
    '{}'::jsonb, NULL, NULL, '', 'Gerbang Utama',
    'attending', now() - interval '30 days', NULL, 'approved', '', now() - interval '35 days', NULL, NULL, NULL
    )
ON CONFLICT DO NOTHING;
