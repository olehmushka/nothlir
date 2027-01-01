// Package postgres keeps the people and the claims about them in PostgreSQL.
package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Store is the tables of people and their claims. It also translates the records for the table of changes.
type Store struct {
	database *platform.Database
}

// NewStore returns a store that works in the transaction of the use case, if there is one.
func NewStore(database *platform.Database) *Store {
	return &Store{database: database}
}

// Add saves a new person with all their claims. It must run in a transaction, because it writes many rows.
func (s *Store) Add(ctx context.Context, person genealogy.Person) error {
	connection := s.database.Connection(ctx)
	if _, err := connection.Exec(ctx, "INSERT INTO nothlir.people (tree, id) VALUES ($1, $2)", person.Tree, person.ID); err != nil {
		return fmt.Errorf("cannot save the person: %w", err)
	}
	for position, name := range person.Names {
		if err := addName(ctx, connection, person, position, name); err != nil {
			return fmt.Errorf("cannot save the name: %w", err)
		}
	}
	if sex := person.Sex; sex != nil {
		_, err := connection.Exec(ctx,
			"INSERT INTO nothlir.sexes (tree, id, person, status, version, value) VALUES ($1, $2, $3, $4, $5, $6)",
			person.Tree, sex.ID, person.ID, sex.Status, sex.Version, sex.Value)
		if err != nil {
			return fmt.Errorf("cannot save the sex: %w", err)
		}
	}
	return nil
}

func addName(ctx context.Context, connection platform.Connection, person genealogy.Person, position int, name genealogy.Name) error {
	_, err := connection.Exec(ctx,
		"INSERT INTO nothlir.names (tree, id, person, position, status, version, type) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		person.Tree, name.ID, person.ID, position, name.Status, name.Version, name.Type)
	if err != nil {
		return err
	}
	for position, form := range name.Forms {
		parts := form.Parts
		_, err := connection.Exec(ctx,
			`INSERT INTO nothlir.name_forms (tree, name, position, language, script, full_name,
				given_name, patronymic, surname, prefix, suffix, original)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			person.Tree, name.ID, position, form.Language, form.Script, form.FullName,
			parts.GivenName, parts.Patronymic, parts.Surname, parts.Prefix, parts.Suffix, form.Original)
		if err != nil {
			return err
		}
	}
	return nil
}

// Person returns genealogy.ErrNotFound if there is no such person in this tree.
func (s *Store) Person(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	person := genealogy.Person{ID: id, Tree: tree}
	// All four are nil when the person has no row for the sex.
	var (
		sexID   *shared.ID
		status  *genealogy.Status
		version *int64
		value   *genealogy.SexValue
	)
	err := s.database.Connection(ctx).QueryRow(ctx,
		`SELECT sexes.id, sexes.status, sexes.version, sexes.value
		FROM nothlir.people LEFT JOIN nothlir.sexes ON sexes.tree = people.tree AND sexes.person = people.id
		WHERE people.tree = $1 AND people.id = $2`, tree, id).Scan(&sexID, &status, &version, &value)
	if errors.Is(err, pgx.ErrNoRows) {
		return genealogy.Person{}, genealogy.ErrNotFound
	}
	if err != nil {
		return genealogy.Person{}, fmt.Errorf("cannot read the person: %w", err)
	}
	if sexID != nil {
		person.Sex = &genealogy.Sex{ID: *sexID, Status: *status, Version: *version, Value: *value}
	}
	if person.Names, err = s.names(ctx, tree, id); err != nil {
		return genealogy.Person{}, fmt.Errorf("cannot read the names: %w", err)
	}
	return person, nil
}

// names reads the names and their forms with one query, so a change at the same moment can't give a half of a name.
func (s *Store) names(ctx context.Context, tree, person shared.ID) ([]genealogy.Name, error) {
	// An error of Query is also in the rows, so it is enough to check it once.
	rows, _ := s.database.Connection(ctx).Query(ctx,
		`SELECT names.id, names.status, names.version, names.type, forms.language, forms.script, forms.full_name,
			forms.given_name, forms.patronymic, forms.surname, forms.prefix, forms.suffix, forms.original
		FROM nothlir.names JOIN nothlir.name_forms AS forms ON forms.tree = names.tree AND forms.name = names.id
		WHERE names.tree = $1 AND names.person = $2
		ORDER BY names.position, forms.position`, tree, person)
	var (
		names []genealogy.Name
		name  genealogy.Name
		form  genealogy.Form
	)
	_, err := pgx.ForEachRow(rows, []any{
		&name.ID, &name.Status, &name.Version, &name.Type, &form.Language, &form.Script, &form.FullName,
		&form.Parts.GivenName, &form.Parts.Patronymic, &form.Parts.Surname, &form.Parts.Prefix, &form.Parts.Suffix, &form.Original,
	}, func() error {
		// The rows of one name come one after another.
		if len(names) == 0 || names[len(names)-1].ID != name.ID {
			names = append(names, name)
		}
		last := &names[len(names)-1]
		last.Forms = append(last.Forms, form)
		return nil
	})
	return names, err
}

// Record saves the change in the table that all contexts share.
func (s *Store) Record(ctx context.Context, change genealogy.Change) error {
	return s.database.Record(ctx, platform.Change{
		Tree: change.Tree, User: change.User, Command: change.Command, Subject: change.Subject,
	})
}
