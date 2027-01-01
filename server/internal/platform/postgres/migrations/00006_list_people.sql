-- +goose Up
-- These two tables hold nothing of their own. They can be made again from the names at any time (MAP-005).

-- Each change of a person locks the row of its tree for sharing, and making the list again locks it alone.
CREATE TABLE nothlir.people_lists (
    tree uuid PRIMARY KEY REFERENCES nothlir.trees (id),
    -- The main language of the tree when the list was made. NULL when the list was never made.
    language text
);

-- One row for each person, ready for sorting (GEN-050).
CREATE TABLE nothlir.people_list_entries (
    tree uuid NOT NULL,
    person uuid NOT NULL,
    -- The default order may depend on the computer. The collation und-x-icu mixes Ґ with Г, and Ї with І. This one does not, and
    -- it sorts the other alphabets well too.
    surname text COLLATE "uk-x-icu" NOT NULL,
    given_name text COLLATE "uk-x-icu" NOT NULL,
    -- People without a surname come last, but an empty text comes first.
    without_surname boolean NOT NULL GENERATED ALWAYS AS (surname = '') STORED,
    PRIMARY KEY (tree, person),
    FOREIGN KEY (tree, person) REFERENCES nothlir.people (tree, id)
);

-- The person is the last one, so people with equal names always have the same order.
CREATE INDEX people_list_entries_order ON nothlir.people_list_entries (tree, without_surname, surname, given_name, person);
