-- Dynamic RBAC (expand phase). Permission keys are owned by
-- internal/lib/permission/catalog.go and re-synced on every boot; the rows
-- below are the snapshot the default role matrix is seeded against.
-- users.role stays as the legacy column, dual-written until it is dropped.
CREATE TABLE permissions (
    key         text PRIMARY KEY,
    module      text NOT NULL,
    label       text NOT NULL,
    description text NOT NULL DEFAULT ''
);

CREATE TABLE roles (
    id           uuid PRIMARY KEY DEFAULT uuidv7(),
    key          text NOT NULL UNIQUE CHECK (key ~ '^[a-z][a-z0-9_]{1,39}$'),
    name         text NOT NULL,
    description  text NOT NULL DEFAULT '',
    is_system    boolean NOT NULL DEFAULT false,
    is_superuser boolean NOT NULL DEFAULT false,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);
-- Only one role may bypass the permission matrix.
CREATE UNIQUE INDEX roles_one_superuser ON roles (is_superuser) WHERE is_superuser;

CREATE TABLE role_permissions (
    role_id        uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_key text NOT NULL REFERENCES permissions (key) ON DELETE CASCADE ON UPDATE CASCADE,
    PRIMARY KEY (role_id, permission_key)
);
CREATE INDEX role_permissions_permission_idx ON role_permissions (permission_key);

-- System role ids are fixed: they mirror the constants in
-- internal/lib/permission/catalog.go and the users.role_id default.
INSERT INTO roles (id, key, name, description, is_system, is_superuser) VALUES
    ('019b0000-0000-7000-8000-000000000001', 'super_user', 'Super User', 'Akses penuh ke seluruh sistem.', true, true),
    ('019b0000-0000-7000-8000-000000000002', 'admin', 'Admin', 'Mengelola seluruh acara, pengguna dan pengaturan.', true, false),
    ('019b0000-0000-7000-8000-000000000003', 'koordinator', 'Koordinator', 'Melihat pengguna; akses acara hanya lewat penugasan.', true, false),
    ('019b0000-0000-7000-8000-000000000004', 'editor', 'Editor', 'Mengelola data master dan template komunikasi.', true, false),
    ('019b0000-0000-7000-8000-000000000005', 'member', 'Member', 'Tanpa izin global; akses acara hanya lewat penugasan.', true, false);

INSERT INTO permissions (key, module, label) VALUES
    ('events.view', 'events', 'Lihat acara'),
    ('events.create', 'events', 'Buat acara'),
    ('events.edit', 'events', 'Ubah acara'),
    ('events.delete', 'events', 'Hapus acara'),
    ('events.publish', 'events', 'Terbitkan acara'),
    ('events.staff', 'events', 'Kelola petugas acara'),
    ('attendees.view', 'attendees', 'Lihat peserta'),
    ('attendees.export', 'attendees', 'Ekspor peserta'),
    ('attendees.manage', 'attendees', 'Kelola peserta'),
    ('checkin.scan', 'checkin', 'Pindai check-in'),
    ('checkin.override', 'checkin', 'Koreksi check-in'),
    ('series.manage', 'series', 'Kelola acara berseri'),
    ('series.cert_issue', 'series', 'Terbitkan sertifikat'),
    ('materials.policy', 'series', 'Atur akses materi'),
    ('master.manage', 'master', 'Kelola data master'),
    ('comms.send', 'comms', 'Kirim komunikasi'),
    ('comms.templates', 'comms', 'Kelola template komunikasi'),
    ('reports.view', 'reports', 'Lihat laporan'),
    ('settings.manage', 'system', 'Kelola pengaturan'),
    ('users.view', 'system', 'Lihat pengguna'),
    ('users.manage', 'system', 'Kelola pengguna'),
    ('roles.manage', 'system', 'Kelola peran'),
    ('audit.view', 'system', 'Lihat log audit');

-- super_user bypasses the matrix and member has no global permission, so
-- neither gets rows. Koordinator and editor reach events only via event_staff.
INSERT INTO role_permissions (role_id, permission_key)
SELECT '019b0000-0000-7000-8000-000000000002'::uuid, key FROM permissions WHERE key <> 'roles.manage'
UNION ALL
SELECT '019b0000-0000-7000-8000-000000000003'::uuid, key FROM permissions WHERE key IN ('users.view')
UNION ALL
SELECT '019b0000-0000-7000-8000-000000000004'::uuid, key FROM permissions WHERE key IN ('master.manage', 'comms.templates');

ALTER TABLE users
    ADD COLUMN role_id uuid REFERENCES roles (id) ON DELETE RESTRICT,
    ADD COLUMN disabled_at timestamptz;

UPDATE users SET role_id = CASE WHEN role = 'super_user'
    THEN '019b0000-0000-7000-8000-000000000001'::uuid
    ELSE '019b0000-0000-7000-8000-000000000005'::uuid END;

-- The default lets the Authula mirror upsert insert members unchanged.
ALTER TABLE users
    ALTER COLUMN role_id SET DEFAULT '019b0000-0000-7000-8000-000000000005',
    ALTER COLUMN role_id SET NOT NULL;
CREATE INDEX users_role_id_idx ON users (role_id);

CREATE TABLE access_audit_logs (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    actor_id    uuid REFERENCES users (id) ON DELETE SET NULL,
    action      text NOT NULL,
    target_type text NOT NULL,
    target_id   uuid NOT NULL,
    before      jsonb,
    after       jsonb,
    request_id  text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX access_audit_logs_target_idx ON access_audit_logs (target_type, target_id, created_at DESC);
CREATE INDEX access_audit_logs_actor_idx ON access_audit_logs (actor_id, created_at DESC);
CREATE INDEX access_audit_logs_time_idx ON access_audit_logs (created_at DESC);
