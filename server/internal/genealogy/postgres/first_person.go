package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// StartWith makes the person the first one if the tree has none. When two people are added at once, the second waits here
// until the transaction of the first one ends.
func (s *Store) StartWith(ctx context.Context, tree, person shared.ID) error {
	_, err := s.database.Connection(ctx).Exec(ctx,
		"INSERT INTO nothlir.first_people (tree, person, version) VALUES ($1, $2, 1) ON CONFLICT (tree) DO NOTHING", tree, person)
	if err != nil {
		return fmt.Errorf("cannot save the first person of the tree: %w", err)
	}
	return nil
}

// FirstPerson returns nil if the tree is empty.
func (s *Store) FirstPerson(ctx context.Context, tree shared.ID) (*genealogy.FirstPerson, error) {
	return s.firstPerson(ctx, "SELECT person, version FROM nothlir.first_people WHERE tree = $1", tree)
}

// FirstPersonForChange locks the row until the transaction ends. It returns nil if the tree is empty.
func (s *Store) FirstPersonForChange(ctx context.Context, tree shared.ID) (*genealogy.FirstPerson, error) {
	return s.firstPerson(ctx, "SELECT person, version FROM nothlir.first_people WHERE tree = $1 FOR UPDATE", tree)
}

func (s *Store) firstPerson(ctx context.Context, sql string, tree shared.ID) (*genealogy.FirstPerson, error) {
	var first genealogy.FirstPerson
	err := s.database.Connection(ctx).QueryRow(ctx, sql, tree).Scan(&first.Person, &first.Version)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the first person of the tree: %w", err)
	}
	return &first, nil
}

// SaveFirstPerson replaces the first person of a tree that has one.
func (s *Store) SaveFirstPerson(ctx context.Context, tree shared.ID, first genealogy.FirstPerson) error {
	_, err := s.database.Connection(ctx).Exec(ctx, "UPDATE nothlir.first_people SET person = $2, version = $3 WHERE tree = $1",
		tree, first.Person, first.Version)
	if err != nil {
		return fmt.Errorf("cannot save the first person of the tree: %w", err)
	}
	return nil
}
