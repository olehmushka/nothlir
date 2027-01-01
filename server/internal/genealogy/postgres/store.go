// Package postgres keeps the people and the claims about them in PostgreSQL.
package postgres

import (
	"context"
	"fmt"
	"slices"
	"time"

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

// Add saves a new person with all their claims. It must run in a transaction, because it writes many rows. The lock of the
// list makes a deletion wait, which could otherwise leave the tree without a first person.
func (s *Store) Add(ctx context.Context, person genealogy.Person) error {
	if _, err := s.lockList(ctx, person.Tree, "SHARE"); err != nil {
		return err
	}
	connection := s.database.Connection(ctx)
	_, err := connection.Exec(ctx, "INSERT INTO nothlir.people (tree, id, version) VALUES ($1, $2, $3)", person.Tree, person.ID, person.Version)
	if err != nil {
		return fmt.Errorf("cannot save the person: %w", err)
	}
	for _, name := range person.Names {
		if err := s.AddName(ctx, person.Tree, person.ID, name); err != nil {
			return err
		}
	}
	if person.Sex == nil {
		return nil
	}
	return s.SaveSex(ctx, person)
}

// AddName puts a new name after the other names of the person. It must run in a transaction that has locked or added the
// person, because two names can't have the same position.
func (s *Store) AddName(ctx context.Context, tree, person shared.ID, name genealogy.Name) error {
	connection := s.database.Connection(ctx)
	_, err := connection.Exec(ctx,
		`INSERT INTO nothlir.names (tree, id, person, position, status, version, type) VALUES ($1, $2, $3,
			(SELECT coalesce(max(position) + 1, 0) FROM nothlir.names WHERE tree = $1 AND person = $3), $4, $5, $6)`,
		tree, name.ID, person, name.Status, name.Version, name.Type)
	if err != nil {
		return fmt.Errorf("cannot save the name: %w", err)
	}
	return addForms(ctx, connection, tree, name)
}

// SaveName replaces a name that exists, with all its forms. It must run in a transaction, because it writes many rows.
func (s *Store) SaveName(ctx context.Context, tree shared.ID, name genealogy.Name) error {
	connection := s.database.Connection(ctx)
	_, err := connection.Exec(ctx, "UPDATE nothlir.names SET status = $3, version = $4, type = $5 WHERE tree = $1 AND id = $2",
		tree, name.ID, name.Status, name.Version, name.Type)
	if err != nil {
		return fmt.Errorf("cannot save the name: %w", err)
	}
	if err := deleteForms(ctx, connection, tree, name.ID); err != nil {
		return err
	}
	return addForms(ctx, connection, tree, name)
}

// DeleteName removes a name with all its forms. It must run in a transaction, because it deletes many rows. The database
// refuses to delete the chosen name of a person.
func (s *Store) DeleteName(ctx context.Context, tree, name shared.ID) error {
	connection := s.database.Connection(ctx)
	if err := deleteForms(ctx, connection, tree, name); err != nil {
		return err
	}
	if _, err := connection.Exec(ctx, "DELETE FROM nothlir.names WHERE tree = $1 AND id = $2", tree, name); err != nil {
		return fmt.Errorf("cannot delete the name: %w", err)
	}
	return nil
}

// SaveMainName saves the chosen name and the version of the person.
func (s *Store) SaveMainName(ctx context.Context, person genealogy.Person) error {
	_, err := s.database.Connection(ctx).Exec(ctx, "UPDATE nothlir.people SET version = $3, main_name = $4 WHERE tree = $1 AND id = $2",
		person.Tree, person.ID, person.Version, person.ChosenName)
	if err != nil {
		return fmt.Errorf("cannot save the main name: %w", err)
	}
	return nil
}

func deleteForms(ctx context.Context, connection platform.Connection, tree, name shared.ID) error {
	if _, err := connection.Exec(ctx, "DELETE FROM nothlir.name_forms WHERE tree = $1 AND name = $2", tree, name); err != nil {
		return fmt.Errorf("cannot delete the forms of the name: %w", err)
	}
	return nil
}

func addForms(ctx context.Context, connection platform.Connection, tree shared.ID, name genealogy.Name) error {
	for position, form := range name.Forms {
		parts := form.Parts
		_, err := connection.Exec(ctx,
			`INSERT INTO nothlir.name_forms (tree, name, position, language, script, full_name,
				given_name, patronymic, surname, prefix, suffix, original)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
			tree, name.ID, position, form.Language, form.Script, form.FullName,
			parts.GivenName, parts.Patronymic, parts.Surname, parts.Prefix, parts.Suffix, form.Original)
		if err != nil {
			return fmt.Errorf("cannot save the form of the name: %w", err)
		}
	}
	return nil
}

// SaveSex adds or replaces the sex of the person, or removes it when it is nil.
func (s *Store) SaveSex(ctx context.Context, person genealogy.Person) error {
	connection, sex := s.database.Connection(ctx), person.Sex
	var err error
	if sex == nil {
		_, err = connection.Exec(ctx, "DELETE FROM nothlir.sexes WHERE tree = $1 AND person = $2", person.Tree, person.ID)
	} else {
		_, err = connection.Exec(ctx,
			`INSERT INTO nothlir.sexes (tree, id, person, status, version, value) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (tree, id) DO UPDATE SET status = excluded.status, version = excluded.version, value = excluded.value`,
			person.Tree, sex.ID, person.ID, sex.Status, sex.Version, sex.Value)
	}
	if err != nil {
		return fmt.Errorf("cannot save the sex: %w", err)
	}
	return nil
}

// PersonForChange locks the row of the person until the transaction ends. The lock has its own query, because a query that
// waits for a lock still sees the old rows of the other tables.
func (s *Store) PersonForChange(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	return s.lockPerson(ctx, tree, id, "SHARE")
}

// lockPerson locks the list with this strength, and then the person.
func (s *Store) lockPerson(ctx context.Context, tree, id shared.ID, listStrength string) (genealogy.Person, error) {
	if _, err := s.lockList(ctx, tree, listStrength); err != nil {
		return genealogy.Person{}, err
	}
	_, err := s.database.Connection(ctx).Exec(ctx, "SELECT FROM nothlir.current_people WHERE tree = $1 AND id = $2 FOR UPDATE", tree, id)
	if err != nil {
		return genealogy.Person{}, fmt.Errorf("cannot lock the person: %w", err)
	}
	return s.Person(ctx, tree, id)
}

// Person returns genealogy.ErrNotFound if there is no such person in this tree.
func (s *Store) Person(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	people, err := s.People(ctx, tree, []shared.ID{id})
	if err != nil {
		return genealogy.Person{}, err
	}
	if len(people) == 0 {
		return genealogy.Person{}, genealogy.ErrNotFound
	}
	return people[0], nil
}

// People returns those of these people who are in this tree, in no special order. It needs two queries for all of them.
func (s *Store) People(ctx context.Context, tree shared.ID, ids []shared.ID) ([]genealogy.Person, error) {
	rows, _ := s.database.Connection(ctx).Query(ctx,
		`SELECT people.id, people.version, people.main_name, sexes.id, sexes.status, sexes.version, sexes.value
		FROM nothlir.current_people AS people LEFT JOIN nothlir.sexes ON sexes.tree = people.tree AND sexes.person = people.id
		WHERE people.tree = $1 AND people.id = ANY($2)`, tree, ids)
	people, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (genealogy.Person, error) {
		person := genealogy.Person{Tree: tree}
		var sex sexColumns
		err := row.Scan(&person.ID, &person.Version, &person.ChosenName, &sex.id, &sex.status, &sex.version, &sex.value)
		person.Sex = sex.claim()
		return person, err
	})
	if err != nil {
		return nil, fmt.Errorf("cannot read the people: %w", err)
	}
	if err := s.addNames(ctx, tree, people); err != nil {
		return nil, fmt.Errorf("cannot read the names: %w", err)
	}
	return people, nil
}

// sexColumns are read with a LEFT JOIN. All four are nil when the person has no row for the sex.
type sexColumns struct {
	id      *shared.ID
	status  *genealogy.Status
	version *int64
	value   *genealogy.SexValue
}

func (c sexColumns) claim() *genealogy.Sex {
	if c.id == nil {
		return nil
	}
	return &genealogy.Sex{ID: *c.id, Status: *c.status, Version: *c.version, Value: *c.value}
}

// names returns the names of each of these people. It reads them and their forms with one query, so a change at the same
// moment can't give a half of a name.
func (s *Store) names(ctx context.Context, tree shared.ID, people ...shared.ID) (map[shared.ID][]genealogy.Name, error) {
	// An error of Query is also in the rows, so it is enough to check it once.
	rows, _ := s.database.Connection(ctx).Query(ctx,
		`SELECT names.person, names.id, names.status, names.version, names.type, forms.language, forms.script, forms.full_name,
			forms.given_name, forms.patronymic, forms.surname, forms.prefix, forms.suffix, forms.original
		FROM nothlir.names JOIN nothlir.name_forms AS forms ON forms.tree = names.tree AND forms.name = names.id
		WHERE names.tree = $1 AND names.person = ANY($2)
		ORDER BY names.person, names.position, forms.position`, tree, people)
	all := map[shared.ID][]genealogy.Name{}
	var (
		person shared.ID
		name   genealogy.Name
		form   genealogy.Form
	)
	_, err := pgx.ForEachRow(rows, []any{
		&person, &name.ID, &name.Status, &name.Version, &name.Type, &form.Language, &form.Script, &form.FullName,
		&form.Parts.GivenName, &form.Parts.Patronymic, &form.Parts.Surname, &form.Parts.Prefix, &form.Parts.Suffix, &form.Original,
	}, func() error {
		// The rows of one name come one after another.
		names := all[person]
		if len(names) == 0 || names[len(names)-1].ID != name.ID {
			names = append(names, name)
			all[person] = names
		}
		last := &names[len(names)-1]
		last.Forms = append(last.Forms, form)
		return nil
	})
	return all, err
}

// These types are claims in the table of changes. Old rows stay in this form, so a field must never get another meaning.
type (
	nameBefore struct {
		Person  string       `json:"person"`
		Status  string       `json:"status"`
		Version int64        `json:"version"`
		Type    string       `json:"type"`
		Forms   []formBefore `json:"forms"`
	}
	formBefore struct {
		Language   string `json:"language"`
		Script     string `json:"script"`
		FullName   string `json:"fullName"`
		GivenName  string `json:"givenName,omitempty"`
		Patronymic string `json:"patronymic,omitempty"`
		Surname    string `json:"surname,omitempty"`
		Prefix     string `json:"prefix,omitempty"`
		Suffix     string `json:"suffix,omitempty"`
		Original   bool   `json:"original"`
	}
	deletedNameBefore struct {
		nameBefore
		// Index is the place among the names of the person, from 0. The main name can depend on it (GEN-015).
		Index int `json:"index"`
		// Chosen says if the user chose this name as the main one.
		Chosen bool `json:"chosen"`
	}
	// choiceBefore has no main name when there was no choice.
	choiceBefore struct {
		Version  int64  `json:"version"`
		MainName string `json:"mainName,omitempty"`
	}
	// deletedPersonBefore has only the IDs of the lost links, because the person and the links stay in their tables (D0012).
	deletedPersonBefore struct {
		Version    int64    `json:"version"`
		Parentages []string `json:"parentages"`
		Unions     []string `json:"unions"`
		// FirstPersonVersion is left out when the tree did not open around this person.
		FirstPersonVersion int64 `json:"firstPersonVersion,omitempty"`
	}
	restoredPersonBefore struct {
		DeletedAt time.Time `json:"deletedAt"`
	}
	firstPersonBefore struct {
		Version int64  `json:"version"`
		Person  string `json:"person"`
	}
	sexBefore struct {
		Person  string `json:"person"`
		Status  string `json:"status"`
		Version int64  `json:"version"`
		Value   string `json:"value"`
	}
	parentageBefore struct {
		Child   string `json:"child"`
		Parent  string `json:"parent"`
		Status  string `json:"status"`
		Version int64  `json:"version"`
		Kind    string `json:"kind"`
	}
	// deletedUnionBefore has no kind when it was not known.
	deletedUnionBefore struct {
		Partners []string           `json:"partners"`
		Kind     *deletedKindBefore `json:"kind,omitempty"`
	}
	deletedKindBefore struct {
		ID      string `json:"id"`
		Status  string `json:"status"`
		Version int64  `json:"version"`
		Value   string `json:"value"`
	}
	unionKindBefore struct {
		Union   string `json:"union"`
		Status  string `json:"status"`
		Version int64  `json:"version"`
		Value   string `json:"value"`
	}
)

func nameRecord(person shared.ID, name genealogy.Name) nameBefore {
	before := nameBefore{Person: person.String(), Status: string(name.Status), Version: name.Version, Type: string(name.Type)}
	for _, form := range name.Forms {
		before.Forms = append(before.Forms, formBefore{
			Language:   string(form.Language),
			Script:     string(form.Script),
			FullName:   form.FullName,
			GivenName:  form.Parts.GivenName,
			Patronymic: form.Parts.Patronymic,
			Surname:    form.Parts.Surname,
			Prefix:     form.Parts.Prefix,
			Suffix:     form.Parts.Suffix,
			Original:   form.Original,
		})
	}
	return before
}

func deletedNameRecord(person genealogy.Person, name genealogy.Name) deletedNameBefore {
	return deletedNameBefore{
		nameBefore: nameRecord(person.ID, name),
		Index:      slices.IndexFunc(person.Names, func(other genealogy.Name) bool { return other.ID == name.ID }),
		Chosen:     person.ChosenName != nil && *person.ChosenName == name.ID,
	}
}

func choiceRecord(person genealogy.Person) choiceBefore {
	before := choiceBefore{Version: person.Version}
	if person.ChosenName != nil {
		before.MainName = person.ChosenName.String()
	}
	return before
}

func deletedPersonRecord(person genealogy.Person, links genealogy.Links, first *genealogy.FirstPerson) deletedPersonBefore {
	// The lists are never nil, so the record has [] and not null.
	before := deletedPersonBefore{Version: person.Version, Parentages: []string{}, Unions: []string{}}
	for _, link := range links.Parentages {
		before.Parentages = append(before.Parentages, link.ID.String())
	}
	for _, union := range links.Unions {
		before.Unions = append(before.Unions, union.ID.String())
	}
	if first != nil {
		before.FirstPersonVersion = first.Version
	}
	return before
}

func deletedUnionRecord(union genealogy.Union) deletedUnionBefore {
	before := deletedUnionBefore{Partners: []string{union.Partners[0].String(), union.Partners[1].String()}}
	if kind := union.Kind; kind != nil {
		before.Kind = &deletedKindBefore{ID: kind.ID.String(), Status: string(kind.Status), Version: kind.Version, Value: string(kind.Value)}
	}
	return before
}

// Record saves the change in the table that all contexts share.
func (s *Store) Record(ctx context.Context, change genealogy.Change) error {
	row := platform.Change{Tree: change.Tree, User: change.User, Command: change.Command, Subject: change.Subject}
	name, sex, person, parentage := change.NameBefore, change.SexBefore, change.PersonBefore, change.ParentageBefore
	union, first := change.UnionBefore, change.FirstPersonBefore
	switch {
	case change.DeletedBefore != nil:
		row.Before = restoredPersonBefore{DeletedAt: change.DeletedBefore.UTC()}
	case change.LinksBefore != nil:
		row.Before = deletedPersonRecord(*person, *change.LinksBefore, first)
	case name != nil && person != nil:
		row.Before = deletedNameRecord(*person, *name)
	case name != nil:
		row.Before = nameRecord(change.Person, *name)
	case person != nil:
		row.Before = choiceRecord(*person)
	case sex != nil:
		row.Before = sexBefore{Person: change.Person.String(), Status: string(sex.Status), Version: sex.Version, Value: string(sex.Value)}
	case parentage != nil:
		row.Before = parentageBefore{
			Child: parentage.Child.String(), Parent: parentage.Parent.String(), Status: string(parentage.Status),
			Version: parentage.Version, Kind: string(parentage.Kind),
		}
	case first != nil:
		row.Before = firstPersonBefore{Version: first.Version, Person: first.Person.String()}
	case union != nil && change.Subject == union.ID:
		row.Before = deletedUnionRecord(*union)
	// Without a kind before, the command created it.
	case union != nil && union.Kind != nil:
		kind := union.Kind
		row.Before = unionKindBefore{Union: union.ID.String(), Status: string(kind.Status), Version: kind.Version, Value: string(kind.Value)}
	}
	return s.database.Record(ctx, row)
}
