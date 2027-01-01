-- +goose Up
-- All changes of links in one tree lock its row here, and so wait for each other. Two links that are right alone could
-- make a circle together (ONT-022), and they can have no person in common.
CREATE TABLE nothlir.link_locks (
    tree uuid PRIMARY KEY REFERENCES nothlir.trees (id)
);

-- One claim that a person is a parent of another one (ONT-020). Both are in the tree of the claim (ONT-030).
CREATE TABLE nothlir.parentages (
    tree uuid NOT NULL,
    id uuid NOT NULL,
    child uuid NOT NULL,
    parent uuid NOT NULL,
    status text NOT NULL CHECK (status <> ''),
    version bigint NOT NULL CHECK (version > 0),
    kind text NOT NULL CHECK (kind IN ('birth', 'genetic', 'adoptive', 'foster', 'step', 'guardian', 'other')),
    PRIMARY KEY (tree, id),
    -- The same two people can have links of different kinds. This index also finds the parents of a child.
    UNIQUE (tree, child, parent, kind),
    -- Nobody is their own parent (ONT-031).
    CHECK (child <> parent),
    FOREIGN KEY (tree, child) REFERENCES nothlir.people (tree, id),
    FOREIGN KEY (tree, parent) REFERENCES nothlir.people (tree, id)
);

-- It finds the children of a parent.
CREATE INDEX parentages_parent ON nothlir.parentages (tree, parent);
