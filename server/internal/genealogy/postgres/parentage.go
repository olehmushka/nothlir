package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// selectIsAncestor goes up from a person, and each step reads only the links of the people found in the step before.
// UNION drops people who were already found, so the search always ends.
const selectIsAncestor = `WITH RECURSIVE ancestors (person) AS (
		SELECT parent FROM nothlir.parentages WHERE tree = $1 AND child = $3 AND kind = ANY($4)
		UNION
		SELECT parentages.parent
		FROM ancestors JOIN nothlir.parentages ON parentages.child = ancestors.person
		WHERE parentages.tree = $1 AND parentages.kind = ANY($4)
	)
	SELECT EXISTS (SELECT FROM ancestors WHERE person = $2)`

// LockLinks makes other changes of links in this tree wait until the transaction ends. It must come before the locks of
// the list and of people. In another order, two transactions could wait for each other for ever.
func (s *Store) LockLinks(ctx context.Context, tree shared.ID) error {
	connection := s.database.Connection(ctx)
	if _, err := connection.Exec(ctx, "INSERT INTO nothlir.link_locks (tree) VALUES ($1) ON CONFLICT DO NOTHING", tree); err != nil {
		return fmt.Errorf("cannot add the lock of the links: %w", err)
	}
	if _, err := connection.Exec(ctx, "SELECT FROM nothlir.link_locks WHERE tree = $1 FOR UPDATE", tree); err != nil {
		return fmt.Errorf("cannot lock the links: %w", err)
	}
	return nil
}

// Parents returns all links of the child to their parents, in no special order.
func (s *Store) Parents(ctx context.Context, tree, child shared.ID) ([]genealogy.Parent, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx,
		`SELECT parentages.id, parentages.status, parentages.version, parentages.kind, parentages.parent,
			sexes.id, sexes.status, sexes.version, sexes.value
		FROM nothlir.parentages LEFT JOIN nothlir.sexes ON sexes.tree = parentages.tree AND sexes.person = parentages.parent
		WHERE parentages.tree = $1 AND parentages.child = $2`, tree, child)
	parents, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (genealogy.Parent, error) {
		parent := genealogy.Parent{Parentage: genealogy.Parentage{Child: child}}
		var sex sexColumns
		err := row.Scan(&parent.ID, &parent.Status, &parent.Version, &parent.Kind, &parent.Parent,
			&sex.id, &sex.status, &sex.version, &sex.value)
		parent.Sex = sex.claim()
		return parent, err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot read the parents: %w", err)
	}
	return parents, nil
}

// IsAncestor says if birth and genetic links lead up from the person to the ancestor.
func (s *Store) IsAncestor(ctx context.Context, tree, ancestor, person shared.ID) (bool, error) {
	var is bool
	err := s.database.Connection(ctx).QueryRow(ctx, selectIsAncestor, tree, ancestor, person, genealogy.AncestorKinds).Scan(&is)
	if err != nil {
		return false, fmt.Errorf("cannot look for the ancestor: %w", err)
	}
	return is, nil
}

// AddParentage saves a new link.
func (s *Store) AddParentage(ctx context.Context, tree shared.ID, parentage genealogy.Parentage) error {
	_, err := s.database.Connection(ctx).Exec(ctx,
		"INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		tree, parentage.ID, parentage.Child, parentage.Parent, parentage.Status, parentage.Version, parentage.Kind)
	if err != nil {
		return fmt.Errorf("cannot save the parentage: %w", err)
	}
	return nil
}
