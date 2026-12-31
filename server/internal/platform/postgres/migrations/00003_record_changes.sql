-- +goose Up
-- The version grows with each change, so an old window can't replace a newer value (MAP-009).
ALTER TABLE nothlir.trees ADD COLUMN version bigint NOT NULL DEFAULT 1 CHECK (version > 0);
-- Only the trees that already exist need the default.
ALTER TABLE nothlir.trees ALTER COLUMN version DROP DEFAULT;

-- One row for each change in any context (MAP-006).
CREATE TABLE nothlir.changes (
    tree uuid NOT NULL REFERENCES nothlir.trees (id),
    id uuid NOT NULL,
    changed_by uuid NOT NULL,
    -- now() is the start of the transaction. A change that waited for another one would then look older than it is.
    changed_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    command text NOT NULL CHECK (command <> ''),
    -- The ID of the thing that changed.
    subject uuid NOT NULL,
    -- NULL when the command created the thing.
    before jsonb,
    PRIMARY KEY (tree, id)
);
