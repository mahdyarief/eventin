CREATE TABLE storefront_revisions (
    number integer PRIMARY KEY CHECK (number > 0),
    id uuid NOT NULL UNIQUE DEFAULT uuidv7(),
    schema_version smallint NOT NULL,
    config jsonb NOT NULL CHECK (jsonb_typeof(config) = 'object'),
    note text NOT NULL DEFAULT '' CHECK (char_length(note) <= 200),
    restored_from integer REFERENCES storefront_revisions (number),
    created_by uuid REFERENCES users (id) ON DELETE SET NULL,
    api_key_id uuid REFERENCES api_keys (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    published_at timestamptz
);
CREATE TABLE storefront_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    live_number integer REFERENCES storefront_revisions (number),
    draft_number integer REFERENCES storefront_revisions (number)
);
INSERT INTO storefront_state DEFAULT VALUES;
INSERT INTO permissions (key, module, label, description) VALUES
    ('storefront.edit', 'storefront', 'Ubah draf tampilan',
     'Mengubah draf tema dan SEO halaman publik.'),
    ('storefront.publish', 'storefront', 'Terbitkan tampilan',
     'Menerbitkan, memulihkan tampilan dan mengubah identitas situs.');
INSERT INTO role_permissions (role_id, permission_key)
SELECT rp.role_id, p.key FROM role_permissions rp
CROSS JOIN (VALUES ('storefront.edit'), ('storefront.publish')) AS p (key)
WHERE rp.permission_key = 'settings.manage';
