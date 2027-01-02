ALTER TABLE organizer
    ADD COLUMN hero_file text NOT NULL DEFAULT '',
    ADD COLUMN hero_hidden boolean NOT NULL DEFAULT false;
