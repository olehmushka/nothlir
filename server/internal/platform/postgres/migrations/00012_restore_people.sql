-- +goose Up
-- The order in which the links were added. An ID does not say it. Restoring a person adds their links in this order (GEN-026).
-- Another tree can have the numbers in between.
ALTER TABLE nothlir.parentages ADD COLUMN position bigint;
-- Only the table of changes knows the order of the links that already exist.
UPDATE nothlir.parentages SET position = places.position
FROM (
    SELECT parentages.tree, parentages.id, row_number() OVER (ORDER BY min(changes.changed_at) NULLS LAST, parentages.id) AS position
    FROM nothlir.parentages LEFT JOIN nothlir.changes
        ON changes.tree = parentages.tree AND changes.subject = parentages.id AND changes.command = 'add_parentage'
    GROUP BY parentages.tree, parentages.id
) AS places
WHERE parentages.tree = places.tree AND parentages.id = places.id;
ALTER TABLE nothlir.parentages ALTER COLUMN position SET NOT NULL;
ALTER TABLE nothlir.parentages ALTER COLUMN position ADD GENERATED ALWAYS AS IDENTITY;
SELECT setval(pg_get_serial_sequence('nothlir.parentages', 'position'), (SELECT coalesce(max(position), 0) + 1 FROM nothlir.parentages), false);

CREATE OR REPLACE VIEW nothlir.current_parentages AS
SELECT parentages.tree, parentages.id, parentages.child, parentages.parent, parentages.status, parentages.version, parentages.kind,
    parentages.position
FROM nothlir.parentages
    JOIN nothlir.people AS children ON children.tree = parentages.tree AND children.id = parentages.child
    JOIN nothlir.people AS parents ON parents.tree = parentages.tree AND parents.id = parentages.parent
WHERE children.deleted_at IS NULL AND parents.deleted_at IS NULL;

-- It has only the deleted people, so their list does not read the whole tree (MAP-007).
CREATE INDEX people_deleted ON nothlir.people (tree, deleted_at, id) WHERE deleted_at IS NOT NULL;
