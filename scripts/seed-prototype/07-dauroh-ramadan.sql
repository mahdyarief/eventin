-- =============================================================================
-- 22. Dauroh gratis dengan kuota per jenis kelamin (000036, 000037)
--     Fakta acara ditulis persis seperti dari penyelenggara (tanggal Hijriah
--     tidak dihitung ulang), WhatsApp wajib, dan pernyataan wajib dicentang.
-- =============================================================================
INSERT INTO events (
    id, slug, title, subtitle, organizer_name, speaker, location, gate,
    starts_at, hijri_date, end_time_label, timezone,
    registration_opens_at, registration_closes_at,
    capacity, enable_area_quota, ikhwan_capacity, akhwat_capacity,
    require_phone, price, status, description_html
)
VALUES (
    '01970000-0000-7000-8000-000000000315',
    'dauroh-ramadan-2027',
    'DAUROH RAMADAN 2027',
    'MENYAMBUT RAMADAN DENGAN ILMU',
    'MT AL MUMTAHANAH',
    'Ustadz Fatahillah Aly, S.Ag., M.Ag. حفظه الله',
    'Masjid Baiturrahman, Mitra Dago Parahyangan, Antapani, Kota Bandung',
    '',
    '2027-01-31 09:00:00+07',
    '30 Rajab 1448 H',
    'Dzuhur',
    'Asia/Jakarta',
    '2027-01-01 00:00:00+07',
    '2027-01-31 09:00:00+07',
    300, true, 100, 200,
    true, 0, 'published',
    '<p>Terbuka untuk umum, khusus peserta yang bersedia mengikuti seluruh rangkaian acara hingga selesai.</p>'
    || '<h3>Ketentuan peserta</h3>'
    || '<ol>'
    || '<li>Wajib mengikuti seluruh rangkaian dauroh dari awal hingga akhir.</li>'
    || '<li>Apabila berhalangan hadir, wajib mencari pengganti dan menginformasikannya kepada panitia.</li>'
    || '<li>Tidak diperkenankan membawa anak berusia di bawah 10 tahun.</li>'
    || '<li>Wajib menjaga adab, ketertiban, dan kebersihan lingkungan masjid.</li>'
    || '<li>Dianjurkan membawa botol minum pribadi (tumbler). Tersedia fasilitas isi ulang air minum.</li>'
    || '</ol>'
    || '<p>Pendaftaran akan ditutup apabila kuota telah terpenuhi. Jazakumullahu khairan. Sampai berjumpa di majelis ilmu, insyaallah.</p>'
)
ON CONFLICT DO NOTHING;

-- Instalasi lama menulis HTM sebagai teks deskripsi; sekarang HTM adalah kolom price (000037).
-- Setelah teksnya hilang, baris ini tidak lagi mengubah apa pun.
UPDATE events
SET price = 0,
    description_html = replace(description_html, '<p><strong>HTM: GRATIS</strong></p>', '')
WHERE slug = 'dauroh-ramadan-2027'
  AND description_html LIKE '%<p><strong>HTM: GRATIS</strong></p>%';

-- Nama, email, WhatsApp, dan jenis kelamin (area) adalah isian bawaan formulir.
INSERT INTO event_form_fields (id, event_id, field_key, label, field_type, required, options, eligibility, sort_order)
VALUES
    ('01970000-0000-7000-8000-000000000481', '01970000-0000-7000-8000-000000000315',
     'domisili', 'Domisili (kota/kabupaten)', 'text', true, '[]'::jsonb, NULL, 0),
    ('01970000-0000-7000-8000-000000000482', '01970000-0000-7000-8000-000000000315',
     'usia', 'Usia', 'number', true, '[]'::jsonb,
     '{"operator":"between","number":1,"number_max":120,"message":"Usia harus antara 1 dan 120 tahun."}'::jsonb, 1),
    ('01970000-0000-7000-8000-000000000483', '01970000-0000-7000-8000-000000000315',
     'pernyataan_1', 'Bersedia mengikuti seluruh rangkaian dauroh dari awal sampai akhir.',
     'checkbox', true, '["Ya, saya menyetujui"]'::jsonb, NULL, 2),
    ('01970000-0000-7000-8000-000000000484', '01970000-0000-7000-8000-000000000315',
     'pernyataan_2', 'Apabila berhalangan hadir, bersedia mencari pengganti dan menginformasikan kepada panitia.',
     'checkbox', true, '["Ya, saya menyetujui"]'::jsonb, NULL, 3),
    ('01970000-0000-7000-8000-000000000485', '01970000-0000-7000-8000-000000000315',
     'pernyataan_3', 'Tidak membawa anak berusia di bawah 10 tahun.',
     'checkbox', true, '["Ya, saya menyetujui"]'::jsonb, NULL, 4),
    ('01970000-0000-7000-8000-000000000486', '01970000-0000-7000-8000-000000000315',
     'pernyataan_4', 'Bersedia menaati seluruh tata tertib dauroh dan menjaga adab di lingkungan masjid.',
     'checkbox', true, '["Ya, saya menyetujui"]'::jsonb, NULL, 5)
ON CONFLICT DO NOTHING;
