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
	// longestIndexed is how many letters of a name are used for sorting and for the filter. PostgreSQL refuses a row of an
	// index over 2704 bytes. A letter has up to 4 bytes, and a row has up to three names.
	longestIndexed = 200
	// batchSize is how many people are in memory at once while the list is made.
	batchSize = 5000
)

// selectListPart starts at a place in the index, so the people before it cost nothing.
const selectListPart = `SELECT surname, given_name, person,
		(SELECT main_name FROM nothlir.current_people AS people WHERE people.tree = entries.tree AND people.id = entries.person)
	FROM nothlir.people_list_entries AS entries
	WHERE tree = $1 AND (without_surname, surname, given_name, person) > ($2, $3, $4, $5)
	ORDER BY without_surname, surname, given_name, person
	LIMIT $6`

// selectFilteredPart reads the names that start with the text from their index. This range is used and not LIKE, because
// the signs of LIKE can be in the text. No letter comes after the last one of Unicode, which is 1114111.
// A person can have many such names, so the rows are grouped. All rows of a person have the same place.
const selectFilteredPart = `SELECT surname, given_name, person,
		(SELECT main_name FROM nothlir.current_people AS people WHERE people.tree = $1 AND people.id = found.person)
	FROM (
		SELECT person, bool_or(without_surname) AS without_surname, any_value(surname) AS surname, any_value(given_name) AS given_name
		FROM nothlir.people_list_names
		WHERE tree = $1 AND name >= $7 AND name < $7 || chr(1114111)
			AND (without_surname, surname, given_name, person) > ($2, $3, $4, $5)
		GROUP BY person
	) AS found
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
	for _, table := range []string{"people_list_entries", "people_list_names"} {
		if _, err := connection.Exec(ctx, "DELETE FROM nothlir."+table+" WHERE tree = $1", tree); err != nil {
			return fmt.Errorf("cannot delete the old list: %w", err)
		}
	}
	// The names wait here until all are known. It is dropped below, so the transaction can make another list.
	if _, err := connection.Exec(ctx, "CREATE TEMPORARY TABLE new_list_names (person uuid, name text) ON COMMIT DROP"); err != nil {
		return fmt.Errorf("cannot create the table for the names: %w", err)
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
		owners, names, err := s.savePlaces(ctx, tree, language, people)
		if err != nil {
			return err
		}
		if _, err := connection.Exec(ctx, "INSERT INTO new_list_names SELECT * FROM unnest($1::uuid[], $2::text[])", owners, names); err != nil {
			return fmt.Errorf("cannot collect the names of the list: %w", err)
		}
		last = people[len(people)-1].ID
	}
	// Names with the same start are then next to each other in the table too. In the order of the people, they would be
	// spread over all of it, and the filter would read almost the whole table until PostgreSQL cleans it (MAP-007).
	_, err = connection.Exec(ctx,
		`INSERT INTO nothlir.people_list_names (tree, name, person, surname, given_name)
		SELECT tree, name, person, surname, given_name
		FROM new_list_names JOIN nothlir.people_list_entries USING (person)
		WHERE tree = $1
		ORDER BY name COLLATE "C", person
		ON CONFLICT DO NOTHING`, tree)
	if err != nil {
		return fmt.Errorf("cannot save the names of the list: %w", err)
	}
	if _, err := connection.Exec(ctx, "DROP TABLE new_list_names"); err != nil {
		return fmt.Errorf("cannot delete the table for the names: %w", err)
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
	return s.saveEntry(ctx, *language, person)
}

// lockList locks the list of the tree until the transaction ends, and returns the language that it was made for. Changes
// of people lock it with SHARE, so they don't wait for each other. Making the list locks it with UPDATE. So it waits for
// the people who are being saved, and nobody is lost. Deleting a person locks it with UPDATE too.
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

// peopleAfter returns the next people in the order of their IDs. They have only their names and
// the choice of the main one.
func (s *Store) peopleAfter(ctx context.Context, tree, last shared.ID) ([]genealogy.Person, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx,
		"SELECT id, main_name FROM nothlir.current_people WHERE tree = $1 AND id > $2 ORDER BY id LIMIT $3", tree, last, batchSize)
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

// savePlaces saves the place of each person. It returns the names that the filter looks at, but does not save them. The
// person at a position in owners has the name at the same position in names.
func (s *Store) savePlaces(ctx context.Context, tree shared.ID, language genealogy.Language, people []genealogy.Person) (owners []shared.ID, names []string, err error) {
	ids, surnames, givenNames := make([]shared.ID, len(people)), make([]string, len(people)), make([]string, len(people))
	for i, person := range people {
		place := person.PlaceIn(language)
		ids[i], surnames[i], givenNames[i] = place.Person, indexed(place.Surname), indexed(place.GivenName)
		for _, name := range person.FilteredNames() {
			owners, names = append(owners, person.ID), append(names, indexed(name))
		}
	}
	_, err = s.database.Connection(ctx).Exec(ctx,
		`INSERT INTO nothlir.people_list_entries (tree, person, surname, given_name)
		SELECT $1, person, surname, given_name FROM unnest($2::uuid[], $3::text[], $4::text[]) AS places (person, surname, given_name)
		ON CONFLICT (tree, person) DO UPDATE SET surname = excluded.surname, given_name = excluded.given_name`,
		tree, ids, surnames, givenNames)
	if err != nil {
		return nil, nil, fmt.Errorf("cannot save the places in the list: %w", err)
	}
	return owners, names, nil
}

// saveEntry saves the place of one person, and the names that the filter looks at.
func (s *Store) saveEntry(ctx context.Context, language genealogy.Language, person genealogy.Person) error {
	tree := person.Tree
	owners, names, err := s.savePlaces(ctx, tree, language, []genealogy.Person{person})
	if err != nil {
		return err
	}
	connection := s.database.Connection(ctx)
	if _, err := connection.Exec(ctx, "DELETE FROM nothlir.people_list_names WHERE tree = $1 AND person = $2", tree, person.ID); err != nil {
		return fmt.Errorf("cannot delete the old names of the list: %w", err)
	}
	// Two long names of a person can have the same indexed part.
	_, err = connection.Exec(ctx,
		`INSERT INTO nothlir.people_list_names (tree, name, person, surname, given_name)
		SELECT tree, name, person, surname, given_name
		FROM unnest($2::uuid[], $3::text[]) AS names (person, name) JOIN nothlir.people_list_entries USING (person)
		WHERE tree = $1
		ON CONFLICT DO NOTHING`, tree, owners, names)
	if err != nil {
		return fmt.Errorf("cannot save the names of the list: %w", err)
	}
	return nil
}

// indexed returns the part of a name that is used for sorting and for the filter.
func indexed(name string) string {
	letters := 0
	for end := range name {
		if letters == longestIndexed {
			return name[:end]
		}
		letters++
	}
	return name
}

// ListPart returns at most this many people who come after the place, or the first ones without a place. With a
// start, they all have a name that starts with it. Names that are longer than longestIndexed are compared up to there.
func (s *Store) ListPart(ctx context.Context, tree shared.ID, start string, after *genealogy.Place, count int) ([]genealogy.ListEntry, error) {
	// Nobody has this place, and it comes before all others: it has a surname, but an empty one.
	place, withoutSurname := genealogy.Place{}, false
	if after != nil {
		place, withoutSurname = *after, after.Surname == ""
	}
	query, arguments := selectListPart, []any{tree, withoutSurname, place.Surname, place.GivenName, place.Person, count}
	if start != "" {
		query, arguments = selectFilteredPart, append(arguments, indexed(start))
	}
	rows, _ := s.database.Connection(ctx).Query(ctx, query, arguments...)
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
