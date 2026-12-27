CREATE TABLE event_form_fields (
    id uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    field_key text NOT NULL CHECK (field_key ~ '^[a-z][a-z0-9_]{0,63}$'),
    label text NOT NULL CHECK (char_length(label) > 0 AND char_length(label) <= 200),
    field_type text NOT NULL CHECK (field_type IN ('text','email','phone','number','select','radio','checkbox','textarea','yesno')),
    required boolean NOT NULL DEFAULT false,
    placeholder text NOT NULL DEFAULT '' CHECK (char_length(placeholder) <= 200),
    help_text text NOT NULL DEFAULT '' CHECK (char_length(help_text) <= 500),
    options jsonb NOT NULL DEFAULT '[]'::jsonb,
    show_if jsonb,
    eligibility jsonb,
    sort_order integer NOT NULL DEFAULT 0 CHECK (sort_order >= 0),
    UNIQUE (event_id, field_key)
);

CREATE INDEX event_form_fields_event_order_idx ON event_form_fields (event_id, sort_order, id);

ALTER TABLE registrations ADD COLUMN answers jsonb NOT NULL DEFAULT '{}'::jsonb;
