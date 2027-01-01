package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Union returns genealogy.ErrNotFound if there is no such union in this tree.
func (s *Store) Union(ctx context.Context, tree, id shared.ID) (genealogy.Union, error) {
	return s.union(ctx, "unions.tree = $1 AND unions.id = $2", tree, id)
}

// UnionOf returns genealogy.ErrNotFound if the two people have no union.
func (s *Store) UnionOf(ctx context.Context, tree shared.ID, partners genealogy.Partners) (genealogy.Union, error) {
	return s.union(ctx, "unions.tree = $1 AND unions.first_partner = $2 AND unions.second_partner = $3", tree, partners[0], partners[1])
}

func (s *Store) union(ctx context.Context, condition string, arguments ...any) (genealogy.Union, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx, selectUnions+" WHERE "+condition, arguments...)
	union, err := pgx.CollectExactlyOneRow(rows, scanUnion)
	if errors.Is(err, pgx.ErrNoRows) {
		return genealogy.Union{}, genealogy.ErrNotFound
	}
	if err != nil {
		return genealogy.Union{}, fmt.Errorf("cannot read the union: %w", err)
	}
	return union, nil
}

const selectUnions = `SELECT unions.id, unions.first_partner, unions.second_partner, kinds.id, kinds.status, kinds.version, kinds.value
	FROM nothlir.current_unions AS unions LEFT JOIN nothlir.union_kinds AS kinds ON kinds.tree = unions.tree AND kinds.of_union = unions.id`

// scanUnion reads a row of a query that starts with selectUnions.
func scanUnion(row pgx.CollectableRow) (genealogy.Union, error) {
	var union genealogy.Union
	// These are nil when the kind is not known.
	var (
		id      *shared.ID
		status  *genealogy.Status
		version *int64
		value   *genealogy.UnionKindValue
	)
	err := row.Scan(&union.ID, &union.Partners[0], &union.Partners[1], &id, &status, &version, &value)
	if id != nil {
		union.Kind = &genealogy.UnionKind{ID: *id, Status: *status, Version: *version, Value: *value}
	}
	return union, err
}

// AddUnion saves a new union after the other ones, and forgets that the user deleted a union of these two people. It must
// run in a transaction, because it writes many rows.
func (s *Store) AddUnion(ctx context.Context, tree shared.ID, union genealogy.Union) error {
	connection := s.database.Connection(ctx)
	_, err := connection.Exec(ctx, "INSERT INTO nothlir.unions (tree, id, first_partner, second_partner) VALUES ($1, $2, $3, $4)",
		tree, union.ID, union.Partners[0], union.Partners[1])
	if err != nil {
		return fmt.Errorf("cannot save the union: %w", err)
	}
	_, err = connection.Exec(ctx, "DELETE FROM nothlir.deleted_unions WHERE tree = $1 AND first_partner = $2 AND second_partner = $3",
		tree, union.Partners[0], union.Partners[1])
	if err != nil {
		return fmt.Errorf("cannot forget the deleted union: %w", err)
	}
	if union.Kind == nil {
		return nil
	}
	return s.SaveUnionKind(ctx, tree, union)
}

// SaveUnionKind adds or replaces the kind of the union, or removes it when it is nil.
func (s *Store) SaveUnionKind(ctx context.Context, tree shared.ID, union genealogy.Union) error {
	connection, kind := s.database.Connection(ctx), union.Kind
	var err error
	if kind == nil {
		_, err = connection.Exec(ctx, "DELETE FROM nothlir.union_kinds WHERE tree = $1 AND of_union = $2", tree, union.ID)
	} else {
		_, err = connection.Exec(ctx,
			`INSERT INTO nothlir.union_kinds (tree, id, of_union, status, version, value) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (tree, id) DO UPDATE SET status = excluded.status, version = excluded.version, value = excluded.value`,
			tree, kind.ID, union.ID, kind.Status, kind.Version, kind.Value)
	}
	if err != nil {
		return fmt.Errorf("cannot save the kind of the union: %w", err)
	}
	return nil
}

// DeleteUnion removes a union with its kind, and remembers the two people. It must run in a transaction, because it
// changes many rows.
func (s *Store) DeleteUnion(ctx context.Context, tree shared.ID, union genealogy.Union) error {
	union.Kind = nil
	if err := s.SaveUnionKind(ctx, tree, union); err != nil {
		return err
	}
	connection := s.database.Connection(ctx)
	if _, err := connection.Exec(ctx, "DELETE FROM nothlir.unions WHERE tree = $1 AND id = $2", tree, union.ID); err != nil {
		return fmt.Errorf("cannot delete the union: %w", err)
	}
	_, err := connection.Exec(ctx, "INSERT INTO nothlir.deleted_unions (tree, first_partner, second_partner) VALUES ($1, $2, $3)",
		tree, union.Partners[0], union.Partners[1])
	if err != nil {
		return fmt.Errorf("cannot remember the deleted union: %w", err)
	}
	return nil
}

// IsUnionDeleted says if the user deleted the union of these two people, and did not add it again.
func (s *Store) IsUnionDeleted(ctx context.Context, tree shared.ID, partners genealogy.Partners) (bool, error) {
	var deleted bool
	err := s.database.Connection(ctx).QueryRow(ctx,
		"SELECT EXISTS (SELECT FROM nothlir.deleted_unions WHERE tree = $1 AND first_partner = $2 AND second_partner = $3)",
		tree, partners[0], partners[1]).Scan(&deleted)
	if err != nil {
		return false, fmt.Errorf("cannot look for the deleted union: %w", err)
	}
	return deleted, nil
}
