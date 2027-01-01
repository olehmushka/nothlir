-- +goose Up
-- Two people as a couple (ONT-023). Both are in the tree of the union (ONT-030).
CREATE TABLE nothlir.unions (
    tree uuid NOT NULL,
    id uuid NOT NULL,
    first_partner uuid NOT NULL,
    second_partner uuid NOT NULL,
    -- The order in which the unions were added. An ID does not say it. Another tree can have the numbers in between.
    position bigint GENERATED ALWAYS AS IDENTITY,
    PRIMARY KEY (tree, id),
    -- The same two people have one union. This index also finds the unions of the first partner.
    UNIQUE (tree, first_partner, second_partner),
    -- The smaller ID comes first, so the same couple can't be here again in the other order. Nobody is their own
    -- partner (ONT-031).
    CHECK (first_partner < second_partner),
    FOREIGN KEY (tree, first_partner) REFERENCES nothlir.people (tree, id),
    FOREIGN KEY (tree, second_partner) REFERENCES nothlir.people (tree, id)
);

-- It finds the unions of the second partner.
CREATE INDEX unions_second_partner ON nothlir.unions (tree, second_partner);

-- The kind of a union without a row here is not known.
CREATE TABLE nothlir.union_kinds (
    tree uuid NOT NULL,
    id uuid NOT NULL,
    of_union uuid NOT NULL,
    status text NOT NULL CHECK (status <> ''),
    version bigint NOT NULL CHECK (version > 0),
    value text NOT NULL CHECK (value IN ('marriage', 'civil_partnership', 'living_together')),
    PRIMARY KEY (tree, id),
    -- Two values for one fact come later, in M02.
    UNIQUE (tree, of_union),
    FOREIGN KEY (tree, of_union) REFERENCES nothlir.unions (tree, id)
);

-- The couples whose union the user deleted. The server does not create such a union again by itself (GEN-012). The row goes
-- away when the union is added again.
CREATE TABLE nothlir.deleted_unions (
    tree uuid NOT NULL,
    first_partner uuid NOT NULL,
    second_partner uuid NOT NULL,
    PRIMARY KEY (tree, first_partner, second_partner),
    CHECK (first_partner < second_partner),
    FOREIGN KEY (tree, first_partner) REFERENCES nothlir.people (tree, id),
    FOREIGN KEY (tree, second_partner) REFERENCES nothlir.people (tree, id)
);
