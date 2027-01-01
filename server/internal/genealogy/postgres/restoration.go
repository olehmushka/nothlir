package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Only this file reads the tables of people and links without their views, because the views leave out the deleted people
// (D0012).

// RestorePerson removes the time of the deletion, and returns it. The names, the sex and the links were never deleted, so the
// views show them again. The lock of the list makes the same people wait as in Add. It must run in a transaction.
func (s *Store) RestorePerson(ctx context.Context, tree, id shared.ID) (time.Time, error) {
	if _, err := s.lockList(ctx, tree, "SHARE"); err != nil {
		return time.Time{}, err
	}
	var deletedAt time.Time
	err := s.database.Connection(ctx).QueryRow(ctx,
		`UPDATE nothlir.people SET deleted_at = NULL WHERE tree = $1 AND id = $2 AND deleted_at IS NOT NULL
		RETURNING old.deleted_at`, tree, id).Scan(&deletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return time.Time{}, genealogy.ErrNotFound
	}
	if err != nil {
		return time.Time{}, fmt.Errorf("cannot restore the person: %w", err)
	}
	return deletedAt, nil
}

// selectDeletedPart starts at a place in an index that has only the deleted people.
const selectDeletedPart = `SELECT id, deleted_at, main_name
	FROM nothlir.people
	WHERE tree = $1 AND deleted_at IS NOT NULL AND (deleted_at, id) < ($2, $3)
	ORDER BY deleted_at DESC, id DESC
	LIMIT $4`

// DeletedPart returns at most this many deleted people who come after the place, or the first ones without a place.
func (s *Store) DeletedPart(ctx context.Context, tree shared.ID, after *genealogy.DeletedPlace, count int) ([]genealogy.DeletedEntry, error) {
	// Every deletion is older than this.
	deletedAt, last := pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, shared.ID{}
	if after != nil {
		deletedAt, last = pgtype.Timestamptz{Time: after.DeletedAt, Valid: true}, after.Person
	}
	rows, _ := s.database.Connection(ctx).Query(ctx, selectDeletedPart, tree, deletedAt, last, count)
	var (
		entries []genealogy.DeletedEntry
		people  []genealogy.Person
		place   genealogy.DeletedPlace
		chosen  *shared.ID
	)
	_, err := pgx.ForEachRow(rows, []any{&place.Person, &place.DeletedAt, &chosen}, func() error {
		entries = append(entries, genealogy.DeletedEntry{Place: place})
		people = append(people, genealogy.Person{ID: place.Person, Tree: tree, ChosenName: chosen})
		return nil
	})
	if err == nil {
		err = s.addNames(ctx, tree, people)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the deleted people: %w", err)
	}
	for i, person := range people {
		if name, ok := person.MainName(); ok {
			entries[i].MainName = &name
		}
	}
	return entries, nil
}
