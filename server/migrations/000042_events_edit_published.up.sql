-- Roles that edit events may hand the new right to an API key. Existing keys
-- keep the scopes they were created with.
INSERT INTO permissions (key, module, label, description) VALUES
    ('events.edit_published', 'events', 'Ubah acara terbit lewat kunci API',
     'Memberi kunci API hak mengubah isi dan gambar acara yang sudah terbit. Panel cukup memakai Ubah acara.');
INSERT INTO role_permissions (role_id, permission_key)
SELECT role_id, 'events.edit_published' FROM role_permissions
WHERE permission_key = 'events.edit';
