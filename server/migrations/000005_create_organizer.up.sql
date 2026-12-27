CREATE TABLE organizer (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    app_name text NOT NULL CHECK (char_length(app_name) BETWEEN 1 AND 60),
    name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 120),
    description text NOT NULL CHECK (char_length(description) <= 500),
    contact text NOT NULL CHECK (char_length(contact) <= 250)
);
