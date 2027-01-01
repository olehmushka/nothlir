package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

const (
	// longestSorted is how many letters of a name are used for sorting. PostgreSQL refuses a row of an index over 2704 bytes.
	longestSorted = 200
	// batchSize is how many people are in memory at once while the list is made.
	batchSize = 5000
)

// selectListPart starts at a place in the index, so the people before it cost nothing.
const selectListPart = `SELECT surname, given_name, person,
		(SELECT main_name FROM nothlir.people WHERE people.tree = entries.tree AND people.id = entries.person)
	FROM nothlir.people_list_entries AS entries
	WHERE tree = $1 AND (without_surname, surname, given_name, person) > ($2, $3, $4, $5)
	ORDER BY without_surname, surname, given_name, person
	LIMIT $6`

// PrepareList makes the list of the tree again if it was made for another language, or never. It must run in a transaction.
func (s *Store) PrepareList(ctx context.Context, tree shared.ID, language genealogy.Language) error {
	connection := s.database.Connection(ctx)
	// Almost always the list is ready, and then there is no need to wait for a lock.
	var made *genealogy.Language
	err := connection.QueryRow(ctx, "SELECT language FROM nothlir.people_lists WHERE tree = $1", tree).Scan(&made)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("cannot read the language of the list: %w", err)
	}
	if made != nil && *made == language {
		return nil
	}
	// Another request could make the list while this one waited.
	if made, err = s.lockList(ctx, tree, "UPDATE"); err != nil || made != nil && *made == language {
		return err
	}
	if _, err := connection.Exec(ctx, "DELETE FROM nothlir.people_list_entries WHERE tree = $1", tree); err != nil {
		return fmt.Errorf("cannot delete the old list: %w", err)
	}
	var last shared.ID
	for {
		people, err := s.peopleAfter(ctx, tree, last)
		if err != nil {
			return fmt.Errorf("cannot read the people for the list: %w", err)
		}
		if len(people) == 0 {
			break
		}
		if err := s.saveEntries(ctx, tree, language, people); err != nil {
			return err
		}
		last = people[len(people)-1].ID
	}
	if _, err := connection.Exec(ctx, "UPDATE nothlir.people_lists SET language = $2 WHERE tree = $1", tree, language); err != nil {
		return fmt.Errorf("cannot save the language of the list: %w", err)
	}
	return nil
}

// SaveInList puts the person in their place in the list. It must run in the transaction that changes the person.
func (s *Store) SaveInList(ctx context.Context, person genealogy.Person) error {
	language, err := s.lockList(ctx, person.Tree, "SHARE")
	// Without a language, the list was never made. The person will be in it when it is.
	if err != nil || language == nil {
		return err
	}
	return s.saveEntries(ctx, person.Tree, *language, []genealogy.Person{person})
}

// lockList locks the list of the tree until the transaction ends, and returns the language that it was made for. Changes
// of people lock it with SHARE, so they don't wait for each other. Making the list locks it with UPDATE. So it waits for
// the people who are being saved, and nobody is lost.
// This lock comes before the lock of a person. In another order, two transactions could wait for each other for ever.
func (s *Store) lockList(ctx context.Context, tree shared.ID, strength string) (*genealogy.Language, error) {
	connection := s.database.Connection(ctx)
	if _, err := connection.Exec(ctx, "INSERT INTO nothlir.people_lists (tree) VALUES ($1) ON CONFLICT DO NOTHING", tree); err != nil {
		return nil, fmt.Errorf("cannot add the list: %w", err)
	}
	var language *genealogy.Language
	err := connection.QueryRow(ctx, "SELECT language FROM nothlir.people_lists WHERE tree = $1 FOR "+strength, tree).Scan(&language)
	if err != nil {
		return nil, fmt.Errorf("cannot lock the list: %w", err)
	}
	return language, nil
}

// peopleAfter returns the next people in the order of their IDs. They have only what the main name depends on.
func (s *Store) peopleAfter(ctx context.Context, tree, last shared.ID) ([]genealogy.Person, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx,
		"SELECT id, main_name FROM nothlir.people WHERE tree = $1 AND id > $2 ORDER BY id LIMIT $3", tree, last, batchSize)
	people, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (genealogy.Person, error) {
		person := genealogy.Person{Tree: tree}
		return person, row.Scan(&person.ID, &person.ChosenName)
	})
	if err != nil {
		return nil, err
	}
	return people, s.addNames(ctx, tree, people)
}

// addNames reads the names of all these people at once.
func (s *Store) addNames(ctx context.Context, tree shared.ID, people []genealogy.Person) error {
	ids := make([]shared.ID, len(people))
	for i, person := range people {
		ids[i] = person.ID
	}
	names, err := s.names(ctx, tree, ids...)
	for i := range people {
		people[i].Names = names[people[i].ID]
	}
	return err
}

func (s *Store) saveEntries(ctx context.Context, tree shared.ID, language genealogy.Language, people []genealogy.Person) error {
	ids, surnames, givenNames := make([]shared.ID, len(people)), make([]string, len(people)), make([]string, len(people))
	for i, person := range people {
		place := person.PlaceIn(language)
		ids[i], surnames[i], givenNames[i] = place.Person, sorted(place.Surname), sorted(place.GivenName)
	}
	_, err := s.database.Connection(ctx).Exec(ctx,
		`INSERT INTO nothlir.people_list_entries (tree, person, surname, given_name)
		SELECT $1, person, surname, given_name FROM unnest($2::uuid[], $3::text[], $4::text[]) AS places (person, surname, given_name)
		ON CONFLICT (tree, person) DO UPDATE SET surname = excluded.surname, given_name = excluded.given_name`,
		tree, ids, surnames, givenNames)
	if err != nil {
		return fmt.Errorf("cannot save the places in the list: %w", err)
	}
	return nil
}

// sorted returns the part of a name that is used for sorting.
func sorted(name string) string {
	letters := 0
	for end := range name {
		if letters == longestSorted {
			return name[:end]
		}
		letters++
	}
	return name
}

// ListPart returns at most this many people who come after the place, or the first ones without a place.
func (s *Store) ListPart(ctx context.Context, tree shared.ID, after *genealogy.Place, count int) ([]genealogy.ListEntry, error) {
	// Nobody has this place, and it comes before all others: it has a surname, but an empty one.
	place, withoutSurname := genealogy.Place{}, false
	if after != nil {
		place, withoutSurname = *after, after.Surname == ""
	}
	rows, _ := s.database.Connection(ctx).Query(ctx, selectListPart, tree, withoutSurname, place.Surname, place.GivenName, place.Person, count)
	var (
		entries []genealogy.ListEntry
		people  []genealogy.Person
		chosen  *shared.ID
	)
	_, err := pgx.ForEachRow(rows, []any{&place.Surname, &place.GivenName, &place.Person, &chosen}, func() error {
		entries = append(entries, genealogy.ListEntry{Place: place})
		people = append(people, genealogy.Person{ID: place.Person, Tree: tree, ChosenName: chosen})
		return nil
	})
	if err == nil {
		err = s.addNames(ctx, tree, people)
	}
	if err != nil {
		return nil, fmt.Errorf("cannot read the list: %w", err)
	}
	for i, person := range people {
		if name, ok := person.MainName(); ok {
			entries[i].MainName = &name
		}
	}
	return entries, nil
}
