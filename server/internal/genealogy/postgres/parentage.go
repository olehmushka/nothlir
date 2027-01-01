package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// selectIsAncestor goes up from a person, and each step reads only the links of the people found in the step before.
// UNION drops people who were already found, so the search always ends. Without links to ignore, $5 can be NULL.
const selectIsAncestor = `WITH RECURSIVE ancestors (person) AS (
		SELECT parent FROM nothlir.current_parentages WHERE tree = $1 AND child = $3 AND kind = ANY($4) AND (id = ANY($5::uuid[])) IS NOT TRUE
		UNION
		SELECT parentages.parent
		FROM ancestors JOIN nothlir.current_parentages AS parentages ON parentages.child = ancestors.person
		WHERE parentages.tree = $1 AND parentages.kind = ANY($4) AND (parentages.id = ANY($5::uuid[])) IS NOT TRUE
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
	return s.parents(ctx, selectParents+" WHERE parentages.tree = $1 AND parentages.child = $2", tree, child)
}

// OtherBirthParents returns the birth links from the birth children of the parent to their other parents.
func (s *Store) OtherBirthParents(ctx context.Context, tree, parent shared.ID) ([]genealogy.Parent, error) {
	return s.parents(ctx, selectParents+` JOIN nothlir.current_parentages AS own ON own.tree = parentages.tree AND own.child = parentages.child
		WHERE own.tree = $1 AND own.parent = $2 AND own.kind = $3 AND parentages.kind = $3 AND parentages.parent <> $2`,
		tree, parent, genealogy.BirthParent)
}

const selectParents = `SELECT parentages.id, parentages.status, parentages.version, parentages.kind, parentages.child, parentages.parent,
		sexes.id, sexes.status, sexes.version, sexes.value
	FROM nothlir.current_parentages AS parentages LEFT JOIN nothlir.sexes ON sexes.tree = parentages.tree AND sexes.person = parentages.parent`

// parents runs a query that starts with selectParents.
func (s *Store) parents(ctx context.Context, query string, arguments ...any) ([]genealogy.Parent, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx, query, arguments...)
	parents, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (genealogy.Parent, error) {
		var parent genealogy.Parent
		var sex sexColumns
		err := row.Scan(&parent.ID, &parent.Status, &parent.Version, &parent.Kind, &parent.Child, &parent.Parent,
			&sex.id, &sex.status, &sex.version, &sex.value)
		parent.Sex = sex.claim()
		return parent, err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot read the parents: %w", err)
	}
	return parents, nil
}

// IsAncestor says if birth and genetic links lead up from the person to the ancestor, without the ignored ones.
func (s *Store) IsAncestor(ctx context.Context, tree, ancestor, person shared.ID, ignored []shared.ID) (bool, error) {
	var is bool
	err := s.database.Connection(ctx).QueryRow(ctx, selectIsAncestor, tree, ancestor, person, genealogy.AncestorKinds, ignored).Scan(&is)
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

// SaveParentage saves the kind, the status and the version of a link that exists.
func (s *Store) SaveParentage(ctx context.Context, tree shared.ID, parentage genealogy.Parentage) error {
	_, err := s.database.Connection(ctx).Exec(ctx,
		"UPDATE nothlir.parentages SET status = $3, version = $4, kind = $5 WHERE tree = $1 AND id = $2",
		tree, parentage.ID, parentage.Status, parentage.Version, parentage.Kind)
	if err != nil {
		return fmt.Errorf("cannot save the parentage: %w", err)
	}
	return nil
}

// DeleteParentage removes a link, and no person.
func (s *Store) DeleteParentage(ctx context.Context, tree, parentage shared.ID) error {
	_, err := s.database.Connection(ctx).Exec(ctx, "DELETE FROM nothlir.parentages WHERE tree = $1 AND id = $2", tree, parentage)
	if err != nil {
		return fmt.Errorf("cannot delete the parentage: %w", err)
	}
	return nil
}
