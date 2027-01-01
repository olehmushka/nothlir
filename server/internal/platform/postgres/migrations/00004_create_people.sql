-- +goose Up
-- Every key has the tree, and every link includes it. So the database itself refuses a link to another tree (ONT-030).
CREATE TABLE nothlir.people (
    tree uuid NOT NULL REFERENCES nothlir.trees (id),
    id uuid NOT NULL,
    PRIMARY KEY (tree, id)
);

CREATE TABLE nothlir.names (
    tree uuid NOT NULL,
    id uuid NOT NULL,
    person uuid NOT NULL,
    -- The order in which the names of the person were added (GEN-015). An ID does not say it.
    position integer NOT NULL,
    status text NOT NULL CHECK (status <> ''),
    version bigint NOT NULL CHECK (version > 0),
    type text NOT NULL CHECK (type <> ''),
    PRIMARY KEY (tree, id),
    UNIQUE (tree, person, position),
    FOREIGN KEY (tree, person) REFERENCES nothlir.people (tree, id)
);

-- A form is a part of its name, so it has no ID, status or version of its own.
CREATE TABLE nothlir.name_forms (
    tree uuid NOT NULL,
    name uuid NOT NULL,
    -- The order in which the forms of the name were added (GEN-042).
    position integer NOT NULL,
    language text NOT NULL,
    script text NOT NULL,
    full_name text NOT NULL CHECK (full_name <> ''),
    -- A part that was left out is an empty text.
    given_name text NOT NULL DEFAULT '',
    patronymic text NOT NULL DEFAULT '',
    surname text NOT NULL DEFAULT '',
    prefix text NOT NULL DEFAULT '',
    suffix text NOT NULL DEFAULT '',
    original boolean NOT NULL,
    PRIMARY KEY (tree, name, position),
    FOREIGN KEY (tree, name) REFERENCES nothlir.names (tree, id)
);

-- A name never has two originals (ONT-040).
CREATE UNIQUE INDEX name_forms_original ON nothlir.name_forms (tree, name) WHERE original;

-- A person without a row here has an unknown sex (GEN-019).
CREATE TABLE nothlir.sexes (
    tree uuid NOT NULL,
    id uuid NOT NULL,
    person uuid NOT NULL,
    status text NOT NULL CHECK (status <> ''),
    version bigint NOT NULL CHECK (version > 0),
    value text NOT NULL CHECK (value IN ('male', 'female', 'other')),
    PRIMARY KEY (tree, id),
    -- Two values for one fact come later, in M02.
    UNIQUE (tree, person),
    FOREIGN KEY (tree, person) REFERENCES nothlir.people (tree, id)
);
