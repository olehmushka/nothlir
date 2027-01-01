-- +goose Up
-- The person around whom a tree opens (KIN-026). An empty tree has no row. The person who is added first makes the row, and
-- the user can choose another one later.
CREATE TABLE nothlir.first_people (
    tree uuid PRIMARY KEY REFERENCES nothlir.trees (id),
    person uuid NOT NULL,
    -- The version grows with each choice, so an old window can't replace a newer one (MAP-009).
    version bigint NOT NULL CHECK (version > 0),
    -- The link includes the tree, so the database itself refuses a person of another tree (ONT-030).
    FOREIGN KEY (tree, person) REFERENCES nothlir.people (tree, id)
);

-- Only the table of changes knows who was added first in the trees that already exist. People without a record come last, so
-- every tree with people gets a first person.
INSERT INTO nothlir.first_people (tree, person, version)
SELECT DISTINCT ON (people.tree) people.tree, people.id, 1
FROM nothlir.people LEFT JOIN nothlir.changes
    ON changes.tree = people.tree AND changes.subject = people.id AND changes.command = 'add_person'
ORDER BY people.tree, changes.changed_at NULLS LAST, people.id;
