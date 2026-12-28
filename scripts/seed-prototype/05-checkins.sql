-- =============================================================================
-- 12. Tiket QR & kode manual + hash SHA-256 sintetis (000004, 000021)
-- =============================================================================
INSERT INTO tickets (id, registration_id, token_hash, code_hash, token, code, revoked_at)
VALUES
    -- Event 301
    ('01970000-0000-7000-8000-000000000701', '01970000-0000-7000-8000-000000000601', sha256('proto-tok-0601'::bytea), sha256('PROTO0601'::bytea), 'proto-tok-0601', 'PROTO0601', NULL),
    ('01970000-0000-7000-8000-000000000702', '01970000-0000-7000-8000-000000000602', sha256('proto-tok-0602'::bytea), sha256('PROTO0602'::bytea), 'proto-tok-0602', 'PROTO0602', NULL),
    ('01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', sha256('proto-tok-0603'::bytea), sha256('PROTO0603'::bytea), 'proto-tok-0603', 'PROTO0603', NULL),
    ('01970000-0000-7000-8000-000000000704', '01970000-0000-7000-8000-000000000604', sha256('proto-tok-0604'::bytea), sha256('PROTO0604'::bytea), 'proto-tok-0604', 'PROTO0604', NULL),
    ('01970000-0000-7000-8000-000000000705', '01970000-0000-7000-8000-000000000605', sha256('proto-tok-0605'::bytea), sha256('PROTO0605'::bytea), 'proto-tok-0605', 'PROTO0605', now() - interval '1 day'),
    ('01970000-0000-7000-8000-000000000706', '01970000-0000-7000-8000-000000000606', sha256('proto-tok-0606'::bytea), sha256('PROTO0606'::bytea), 'proto-tok-0606', 'PROTO0606', NULL),
    -- Event 302
    ('01970000-0000-7000-8000-000000000711', '01970000-0000-7000-8000-000000000611', sha256('proto-tok-0611'::bytea), sha256('PROTO0611'::bytea), 'proto-tok-0611', 'PROTO0611', NULL),
    ('01970000-0000-7000-8000-000000000712', '01970000-0000-7000-8000-000000000612', sha256('proto-tok-0612'::bytea), sha256('PROTO0612'::bytea), 'proto-tok-0612', 'PROTO0612', NULL),
    ('01970000-0000-7000-8000-000000000713', '01970000-0000-7000-8000-000000000613', sha256('proto-tok-0613'::bytea), sha256('PROTO0613'::bytea), 'proto-tok-0613', 'PROTO0613', NULL),
    ('01970000-0000-7000-8000-000000000714', '01970000-0000-7000-8000-000000000614', sha256('proto-tok-0614'::bytea), sha256('PROTO0614'::bytea), 'proto-tok-0614', 'PROTO0614', NULL),
    -- Event 303
    ('01970000-0000-7000-8000-000000000721', '01970000-0000-7000-8000-000000000621', sha256('proto-tok-0621'::bytea), sha256('PROTO0621'::bytea), 'proto-tok-0621', 'PROTO0621', NULL),
    ('01970000-0000-7000-8000-000000000722', '01970000-0000-7000-8000-000000000622', sha256('proto-tok-0622'::bytea), sha256('PROTO0622'::bytea), 'proto-tok-0622', 'PROTO0622', NULL),
    ('01970000-0000-7000-8000-000000000723', '01970000-0000-7000-8000-000000000623', sha256('proto-tok-0623'::bytea), sha256('PROTO0623'::bytea), 'proto-tok-0623', 'PROTO0623', now() - interval '2 days'),
    -- Event 305
    ('01970000-0000-7000-8000-000000000731', '01970000-0000-7000-8000-000000000631', sha256('proto-tok-0631'::bytea), sha256('PROTO0631'::bytea), 'proto-tok-0631', 'PROTO0631', NULL),
    ('01970000-0000-7000-8000-000000000732', '01970000-0000-7000-8000-000000000632', sha256('proto-tok-0632'::bytea), sha256('PROTO0632'::bytea), 'proto-tok-0632', 'PROTO0632', NULL),
    -- Kajian Berseri (311-314)
    ('01970000-0000-7000-8000-000000000741', '01970000-0000-7000-8000-000000000641', sha256('proto-tok-0641'::bytea), sha256('PROTO0641'::bytea), 'proto-tok-0641', 'PROTO0641', NULL),
    ('01970000-0000-7000-8000-000000000742', '01970000-0000-7000-8000-000000000642', sha256('proto-tok-0642'::bytea), sha256('PROTO0642'::bytea), 'proto-tok-0642', 'PROTO0642', NULL),
    ('01970000-0000-7000-8000-000000000743', '01970000-0000-7000-8000-000000000643', sha256('proto-tok-0643'::bytea), sha256('PROTO0643'::bytea), 'proto-tok-0643', 'PROTO0643', NULL),
    ('01970000-0000-7000-8000-000000000744', '01970000-0000-7000-8000-000000000644', sha256('proto-tok-0644'::bytea), sha256('PROTO0644'::bytea), 'proto-tok-0644', 'PROTO0644', NULL),
    ('01970000-0000-7000-8000-000000000745', '01970000-0000-7000-8000-000000000645', sha256('proto-tok-0645'::bytea), sha256('PROTO0645'::bytea), 'proto-tok-0645', 'PROTO0645', NULL),
    ('01970000-0000-7000-8000-000000000746', '01970000-0000-7000-8000-000000000646', sha256('proto-tok-0646'::bytea), sha256('PROTO0646'::bytea), 'proto-tok-0646', 'PROTO0646', NULL),
    ('01970000-0000-7000-8000-000000000747', '01970000-0000-7000-8000-000000000647', sha256('proto-tok-0647'::bytea), sha256('PROTO0647'::bytea), 'proto-tok-0647', 'PROTO0647', NULL),
    ('01970000-0000-7000-8000-000000000748', '01970000-0000-7000-8000-000000000648', sha256('proto-tok-0648'::bytea), sha256('PROTO0648'::bytea), 'proto-tok-0648', 'PROTO0648', NULL),
    ('01970000-0000-7000-8000-000000000751', '01970000-0000-7000-8000-000000000651', sha256('proto-tok-0651'::bytea), sha256('PROTO0651'::bytea), 'proto-tok-0651', 'PROTO0651', NULL),
    ('01970000-0000-7000-8000-000000000752', '01970000-0000-7000-8000-000000000652', sha256('proto-tok-0652'::bytea), sha256('PROTO0652'::bytea), 'proto-tok-0652', 'PROTO0652', NULL),
    ('01970000-0000-7000-8000-000000000753', '01970000-0000-7000-8000-000000000653', sha256('proto-tok-0653'::bytea), sha256('PROTO0653'::bytea), 'proto-tok-0653', 'PROTO0653', NULL),
    ('01970000-0000-7000-8000-000000000754', '01970000-0000-7000-8000-000000000654', sha256('proto-tok-0654'::bytea), sha256('PROTO0654'::bytea), 'proto-tok-0654', 'PROTO0654', NULL),
    ('01970000-0000-7000-8000-000000000761', '01970000-0000-7000-8000-000000000661', sha256('proto-tok-0661'::bytea), sha256('PROTO0661'::bytea), 'proto-tok-0661', 'PROTO0661', NULL),
    ('01970000-0000-7000-8000-000000000762', '01970000-0000-7000-8000-000000000662', sha256('proto-tok-0662'::bytea), sha256('PROTO0662'::bytea), 'proto-tok-0662', 'PROTO0662', NULL),
    ('01970000-0000-7000-8000-000000000764', '01970000-0000-7000-8000-000000000664', sha256('proto-tok-0664'::bytea), sha256('PROTO0664'::bytea), 'proto-tok-0664', 'PROTO0664', NULL),
    ('01970000-0000-7000-8000-000000000771', '01970000-0000-7000-8000-000000000671', sha256('proto-tok-0671'::bytea), sha256('PROTO0671'::bytea), 'proto-tok-0671', 'PROTO0671', NULL)
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 13. Check-in, check-out, undone correction + checkin_requests (000004, 000023)
-- =============================================================================
INSERT INTO checkins (
    ticket_id, checked_by, checked_at, gate,
    status, checked_out_at, checked_out_by, checked_out_gate, reentry_count
)
VALUES
    -- Event 301
    ('01970000-0000-7000-8000-000000000701', '01970000-0000-7000-8000-000000000053', now() - interval '2 hours', 'Gerbang Ikhwan (Barat)', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000702', '01970000-0000-7000-8000-000000000054', now() - interval '115 minutes', 'Gerbang Akhwat (Timur)', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000053', now() - interval '110 minutes', 'Gerbang Ikhwan (Barat)', 'checked_out', now() - interval '30 minutes', '01970000-0000-7000-8000-000000000053', 'Gerbang Ikhwan (Barat)', 1),
    ('01970000-0000-7000-8000-000000000706', '01970000-0000-7000-8000-000000000054', now() - interval '100 minutes', 'Gerbang Akhwat (Timur)', 'undone', NULL, NULL, '', 0),
    -- Event 305 (closed)
    ('01970000-0000-7000-8000-000000000731', '01970000-0000-7000-8000-000000000053', now() - interval '15 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000732', '01970000-0000-7000-8000-000000000053', now() - interval '15 days' + interval '3 hours', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    -- Kajian Berseri (311-314)
    -- Bapak Hendri: hadir P1, P2, P3 (3/4 = 75%)
    ('01970000-0000-7000-8000-000000000741', '01970000-0000-7000-8000-000000000053', now() - interval '28 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000743', '01970000-0000-7000-8000-000000000053', now() - interval '21 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000745', '01970000-0000-7000-8000-000000000053', now() - interval '14 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    -- Ibu Wulan: hadir P1, P2 (2/4 = 50% -> belum berhak)
    ('01970000-0000-7000-8000-000000000742', '01970000-0000-7000-8000-000000000054', now() - interval '28 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000744', '01970000-0000-7000-8000-000000000054', now() - interval '21 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    -- Dewi: hadir 4/4 (100%)
    ('01970000-0000-7000-8000-000000000751', '01970000-0000-7000-8000-000000000054', now() - interval '28 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000752', '01970000-0000-7000-8000-000000000054', now() - interval '21 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000753', '01970000-0000-7000-8000-000000000054', now() - interval '14 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000754', '01970000-0000-7000-8000-000000000054', now() - interval '7 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    -- Farhan: hadir 3/4 (75%)
    ('01970000-0000-7000-8000-000000000761', '01970000-0000-7000-8000-000000000053', now() - interval '28 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000762', '01970000-0000-7000-8000-000000000053', now() - interval '21 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    ('01970000-0000-7000-8000-000000000764', '01970000-0000-7000-8000-000000000053', now() - interval '7 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0),
    -- Gilang: hadir 1/4 (25%)
    ('01970000-0000-7000-8000-000000000771', '01970000-0000-7000-8000-000000000053', now() - interval '28 days', 'Gerbang Utama', 'checked_in', NULL, NULL, '', 0)
ON CONFLICT DO NOTHING;

INSERT INTO checkin_requests (event_id, user_id, request_id, fingerprint, ticket_id, accepted)
VALUES
    ('01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000053', '01970000-0000-7000-8000-000000000801', sha256('req-0801'::bytea), '01970000-0000-7000-8000-000000000701', true),
    ('01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000054', '01970000-0000-7000-8000-000000000802', sha256('req-0802'::bytea), '01970000-0000-7000-8000-000000000702', true)
ON CONFLICT DO NOTHING;

-- =============================================================================
-- 14. Scan logs & audit log koreksi check-in (000022, 000023)
-- =============================================================================
INSERT INTO checkin_scan_logs (
    id, event_id, ticket_id, registration_id, session_id, scanned_by, scanned_at,
    gate, method, status, message, attendee_name
)
VALUES
    ('01970000-0000-7000-8000-000000000821', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000701', '01970000-0000-7000-8000-000000000601', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '120 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'accepted', 'Check-in berhasil.', 'Raka Hidayat (Keluarga)'),
    ('01970000-0000-7000-8000-000000000822', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000701', '01970000-0000-7000-8000-000000000601', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '118 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'already_checked_in', 'Tiket sudah pernah check-in.', 'Raka Hidayat (Keluarga)'),
    ('01970000-0000-7000-8000-000000000823', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000702', '01970000-0000-7000-8000-000000000602', '01970000-0000-7000-8000-000000000402', '01970000-0000-7000-8000-000000000054', now() - interval '115 minutes', 'Gerbang Akhwat (Timur)', 'code', 'accepted', 'Check-in via kode manual berhasil.', 'Sari Hidayat (Keluarga)'),
    ('01970000-0000-7000-8000-000000000824', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '110 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'accepted', 'Check-in berhasil.', 'Dimas Mahasiswa'),
    ('01970000-0000-7000-8000-000000000825', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '70 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'checked_out', 'Peserta keluar sementara.', 'Dimas Mahasiswa'),
    ('01970000-0000-7000-8000-000000000826', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '50 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'reentered', 'Peserta masuk kembali (re-entry #1).', 'Dimas Mahasiswa'),
    ('01970000-0000-7000-8000-000000000827', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000705', '01970000-0000-7000-8000-000000000605', '01970000-0000-7000-8000-000000000403', '01970000-0000-7000-8000-000000000053', now() - interval '45 minutes', 'Gerbang Selatan', 'search', 'revoked', 'Tiket telah dibatalkan oleh peserta.', 'Yusuf Saputra'),
    ('01970000-0000-7000-8000-000000000828', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000704', '01970000-0000-7000-8000-000000000604', '01970000-0000-7000-8000-000000000401', '01970000-0000-7000-8000-000000000053', now() - interval '40 minutes', 'Gerbang Ikhwan (Barat)', 'qr', 'wrong_session', 'Tiket terdaftar untuk Sesi 2.', 'Nisa Rahmawati')
ON CONFLICT DO NOTHING;

INSERT INTO checkin_audit_logs (
    id, event_id, ticket_id, registration_id, action, actor_id, acted_at,
    gate, reason, previous_checked_at, previous_gate, previous_status
)
VALUES
    ('01970000-0000-7000-8000-000000000841', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', 'check_out', '01970000-0000-7000-8000-000000000053', now() - interval '70 minutes', 'Gerbang Ikhwan (Barat)', 'Keluar sementara untuk keperluan ibadah.', now() - interval '110 minutes', 'Gerbang Ikhwan (Barat)', 'checked_in'),
    ('01970000-0000-7000-8000-000000000842', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000703', '01970000-0000-7000-8000-000000000603', 'reentry', '01970000-0000-7000-8000-000000000053', now() - interval '50 minutes', 'Gerbang Ikhwan (Barat)', 'Kembali masuk ke aula utama.', now() - interval '70 minutes', 'Gerbang Ikhwan (Barat)', 'checked_out'),
    ('01970000-0000-7000-8000-000000000843', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000706', '01970000-0000-7000-8000-000000000606', 'undo', '01970000-0000-7000-8000-000000000054', now() - interval '90 minutes', 'Gerbang Akhwat (Timur)', 'Salah pindai saat antrean padat.', now() - interval '100 minutes', 'Gerbang Akhwat (Timur)', 'checked_in'),
    ('01970000-0000-7000-8000-000000000844', '01970000-0000-7000-8000-000000000301', '01970000-0000-7000-8000-000000000702', '01970000-0000-7000-8000-000000000602', 'correction', '01970000-0000-7000-8000-000000000052', now() - interval '85 minutes', 'Gerbang Akhwat (Timur)', 'Koreksi pencatatan gerbang masuk.', now() - interval '115 minutes', 'Gerbang Utama', 'checked_in')
ON CONFLICT DO NOTHING;
