// Package postgres keeps the trees in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

const selectTrees = "SELECT id, name, owner, main_language, second_language, version FROM nothlir.trees "

// Store is the table of trees. It also translates the records for the table of changes.
type Store struct {
	database *platform.Database
}

// NewStore returns a store that works in the transaction of the use case, if there is one.
func NewStore(database *platform.Database) *Store {
	return &Store{database: database}
}

// Add saves a new tree.
func (s *Store) Add(ctx context.Context, tree trees.Tree) error {
	_, err := s.database.Connection(ctx).Exec(ctx,
		"INSERT INTO nothlir.trees (id, name, owner, main_language, second_language, version) VALUES ($1, $2, $3, $4, $5, $6)",
		tree.ID, tree.Name, tree.Owner, tree.MainLanguage, tree.SecondLanguage, tree.Version)
	if err != nil {
		return fmt.Errorf("cannot save the tree: %w", err)
	}
	return nil
}

// Tree returns trees.ErrNotFound if there is no such tree.
func (s *Store) Tree(ctx context.Context, id shared.ID) (trees.Tree, error) {
	return s.one(ctx, selectTrees+"WHERE id = $1", id)
}

// TreeForChange locks the row until the transaction ends.
func (s *Store) TreeForChange(ctx context.Context, id shared.ID) (trees.Tree, error) {
	return s.one(ctx, selectTrees+"WHERE id = $1 FOR UPDATE", id)
}

func (s *Store) one(ctx context.Context, sql string, id shared.ID) (trees.Tree, error) {
	// An error of Query is also in the rows, so it is enough to check it once.
	rows, _ := s.database.Connection(ctx).Query(ctx, sql, id)
	tree, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[trees.Tree])
	if errors.Is(err, pgx.ErrNoRows) {
		return trees.Tree{}, trees.ErrNotFound
	}
	if err != nil {
		return trees.Tree{}, fmt.Errorf("cannot read the tree: %w", err)
	}
	return tree, nil
}

// TreesOf returns the trees of an owner, sorted by name.
func (s *Store) TreesOf(ctx context.Context, owner shared.ID) ([]trees.Tree, error) {
	// Two trees can have the same name. The ID keeps their order the same in every answer.
	rows, _ := s.database.Connection(ctx).Query(ctx, selectTrees+"WHERE owner = $1 ORDER BY name, id", owner)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[trees.Tree])
	if err != nil {
		return nil, fmt.Errorf("cannot read the trees: %w", err)
	}
	return list, nil
}

// Save replaces the values that a command can change. The owner is not one of them.
func (s *Store) Save(ctx context.Context, tree trees.Tree) error {
	_, err := s.database.Connection(ctx).Exec(ctx,
		"UPDATE nothlir.trees SET name = $2, main_language = $3, second_language = $4, version = $5 WHERE id = $1",
		tree.ID, tree.Name, tree.MainLanguage, tree.SecondLanguage, tree.Version)
	if err != nil {
		return fmt.Errorf("cannot save the tree: %w", err)
	}
	return nil
}

// treeBefore is a tree in the table of changes. Old rows stay in this form, so a field must never get another meaning.
type treeBefore struct {
	Name           string  `json:"name"`
	MainLanguage   string  `json:"mainLanguage"`
	SecondLanguage *string `json:"secondLanguage,omitempty"`
	Version        int64   `json:"version"`
}

// Record saves the change in the table that all contexts share.
func (s *Store) Record(ctx context.Context, change trees.Change) error {
	row := platform.Change{Tree: change.Tree, User: change.User, Command: change.Command, Subject: change.Tree}
	if before := change.Before; before != nil {
		row.Before = treeBefore{
			Name:           before.Name,
			MainLanguage:   string(before.MainLanguage),
			SecondLanguage: (*string)(before.SecondLanguage),
			Version:        before.Version,
		}
	}
	return s.database.Record(ctx, row)
}
