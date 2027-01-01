-- +goose Up
-- The choice of the main name belongs to the person, so the person has a version for it (MAP-009).
ALTER TABLE nothlir.people ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK (version > 0);
-- Only the people that already exist need the default.
ALTER TABLE nothlir.people ALTER COLUMN version DROP DEFAULT;

-- NULL when the user has not chosen a main name (GEN-015).
ALTER TABLE nothlir.people ADD COLUMN main_name uuid;

-- The link includes the person, so the database itself refuses the name of another person.
ALTER TABLE nothlir.names ADD UNIQUE (tree, person, id);
ALTER TABLE nothlir.people ADD FOREIGN KEY (tree, id, main_name) REFERENCES nothlir.names (tree, person, id);
