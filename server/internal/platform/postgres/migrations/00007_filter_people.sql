-- +goose Up
-- Each given name and surname in every form of every name of a person, for the filter (GEN-051). Like the list, this table
-- holds nothing of its own. Its rows also have the place of the person in the list. So the filter reads only the people that
-- it finds, and does not need to look up each place.
CREATE TABLE nothlir.people_list_names (
    tree uuid NOT NULL,
    -- In small letters. The collation C compares byte by byte, so names with the same start are next to each other.
    name text COLLATE "C" NOT NULL CHECK (name <> ''),
    person uuid NOT NULL,
    surname text COLLATE "uk-x-icu" NOT NULL,
    given_name text COLLATE "uk-x-icu" NOT NULL,
    without_surname boolean NOT NULL GENERATED ALWAYS AS (surname = '') STORED,
    PRIMARY KEY (tree, name, person) INCLUDE (without_surname, surname, given_name),
    FOREIGN KEY (tree, person) REFERENCES nothlir.people (tree, id)
);

-- A change of a person replaces all their rows.
CREATE INDEX people_list_names_person ON nothlir.people_list_names (tree, person);

-- The lists that exist have no names here, so each one is made again when it is read.
UPDATE nothlir.people_lists SET language = NULL;
