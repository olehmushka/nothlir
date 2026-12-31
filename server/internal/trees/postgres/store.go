// Package postgres keeps the trees in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

const selectTrees = "SELECT id, name, owner, main_language, second_language FROM nothlir.trees "

// Store is the table of trees.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns a store that uses the connections of the pool.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Add saves a new tree.
func (s *Store) Add(ctx context.Context, tree trees.Tree) error {
	_, err := s.pool.Exec(ctx,
		"INSERT INTO nothlir.trees (id, name, owner, main_language, second_language) VALUES ($1, $2, $3, $4, $5)",
		tree.ID, tree.Name, tree.Owner, tree.MainLanguage, tree.SecondLanguage)
	if err != nil {
		return fmt.Errorf("cannot save the tree: %w", err)
	}
	return nil
}

// Tree returns trees.ErrNotFound if there is no such tree.
func (s *Store) Tree(ctx context.Context, id shared.ID) (trees.Tree, error) {
	// An error of Query is also in the rows, so it is enough to check it once.
	rows, _ := s.pool.Query(ctx, selectTrees+"WHERE id = $1", id)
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
	rows, _ := s.pool.Query(ctx, selectTrees+"WHERE owner = $1 ORDER BY name, id", owner)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[trees.Tree])
	if err != nil {
		return nil, fmt.Errorf("cannot read the trees: %w", err)
	}
	return list, nil
}
