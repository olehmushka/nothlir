-- +goose Up
-- The time of the deletion. It is NULL for everyone who is not deleted (D0012).
ALTER TABLE nothlir.people ADD COLUMN deleted_at timestamptz;

-- The order in which the people were added. An ID does not say it. When the first person of a tree is deleted, the next one
-- is found with it (KIN-026). Another tree can have the numbers in between.
ALTER TABLE nothlir.people ADD COLUMN position bigint;
-- Only the table of changes knows the order of the people that already exist. It is the same order as in the migration 10.
UPDATE nothlir.people SET position = places.position
FROM (
    SELECT people.tree, people.id, row_number() OVER (ORDER BY min(changes.changed_at) NULLS LAST, people.id) AS position
    FROM nothlir.people LEFT JOIN nothlir.changes
        ON changes.tree = people.tree AND changes.subject = people.id AND changes.command = 'add_person'
    GROUP BY people.tree, people.id
) AS places
WHERE people.tree = places.tree AND people.id = places.id;
ALTER TABLE nothlir.people ALTER COLUMN position SET NOT NULL;
ALTER TABLE nothlir.people ALTER COLUMN position ADD GENERATED ALWAYS AS IDENTITY;
SELECT setval(pg_get_serial_sequence('nothlir.people', 'position'), (SELECT coalesce(max(position), 0) + 1 FROM nothlir.people), false);

-- It has the deleted people too. Without them it is smaller, and PostgreSQL then sometimes uses it to look for an ID, and
-- reads the whole tree (MAP-007).
CREATE INDEX people_position ON nothlir.people (tree, position);

-- Everything that reads people or links uses these views, so nobody sees a deleted person. A link counts only when both of
-- its people are not deleted.
CREATE VIEW nothlir.current_people AS
SELECT tree, id, version, main_name, position
FROM nothlir.people
WHERE deleted_at IS NULL;

CREATE VIEW nothlir.current_parentages AS
SELECT parentages.tree, parentages.id, parentages.child, parentages.parent, parentages.status, parentages.version, parentages.kind
FROM nothlir.parentages
    JOIN nothlir.people AS children ON children.tree = parentages.tree AND children.id = parentages.child
    JOIN nothlir.people AS parents ON parents.tree = parentages.tree AND parents.id = parentages.parent
WHERE children.deleted_at IS NULL AND parents.deleted_at IS NULL;

CREATE VIEW nothlir.current_unions AS
SELECT unions.tree, unions.id, unions.first_partner, unions.second_partner, unions.position
FROM nothlir.unions
    JOIN nothlir.people AS first_partners ON first_partners.tree = unions.tree AND first_partners.id = unions.first_partner
    JOIN nothlir.people AS second_partners ON second_partners.tree = unions.tree AND second_partners.id = unions.second_partner
WHERE first_partners.deleted_at IS NULL AND second_partners.deleted_at IS NULL;
