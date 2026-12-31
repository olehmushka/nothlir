-- +goose Up
-- A tree has one owner in its own row, so the database itself refuses a tree with none or with two (TRE-001).
CREATE TABLE nothlir.trees (
    id uuid PRIMARY KEY,
    name text NOT NULL CHECK (name <> ''),
    owner uuid NOT NULL,
    main_language text NOT NULL,
    second_language text CHECK (second_language <> main_language)
);

CREATE INDEX trees_owner ON nothlir.trees (owner);
