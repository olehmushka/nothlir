package postgres_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	genealogytrees "github.com/olehmushka/nothlir/server/internal/genealogy/trees"
	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	treespostgres "github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

// fixture has the real service of this context and of Trees on one real database.
type fixture struct {
	people   *genealogy.Service
	trees    *trees.Service
	database *platform.Database
	user     shared.ID
}

func open(t *testing.T) fixture {
	t.Helper()
	return openAt(t, postgrestest.Create(t))
}

// openAt is like a start of the server with this database.
func openAt(t *testing.T, databaseURL string) fixture {
	t.Helper()
	database, err := platform.New(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	treeStore := treespostgres.NewStore(database)
	treeService := trees.NewService(treeStore, treeStore, database)
	store := postgres.NewStore(database)
	return fixture{genealogy.NewService(store, store, database, genealogytrees.NewAccess(treeService)), treeService, database, shared.NewID()}
}

func (f fixture) tree(t *testing.T) shared.ID {
	t.Helper()
	tree, err := f.trees.Create(t.Context(), f.user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	return tree.ID
}

func (f fixture) add(t *testing.T, tree shared.ID, values genealogy.NewPersonValues) genealogy.Person {
	t.Helper()
	person, err := f.people.Add(t.Context(), f.user, tree, values)
	if err != nil {
		t.Fatal(err)
	}
	return person
}

func (f fixture) count(t *testing.T, table string) int {
	t.Helper()
	var count int
	if err := f.database.Connection(t.Context()).QueryRow(t.Context(),
		"SELECT count(*) FROM "+pgx.Identifier{"nothlir", table}.Sanitize()).Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

// olena has two names, and the birth name is not the first one.
func olena() genealogy.NewPersonValues {
	female := "female"
	return genealogy.NewPersonValues{Sex: &female, Names: []genealogy.NewNameValues{
		{Type: "married", Forms: []genealogy.NewForm{{Language: "uk", FullName: "Олена Бондар", Original: true}}},
		{Type: "birth", Forms: []genealogy.NewForm{
			{Language: "en", Parts: genealogy.Parts{GivenName: "Olena", Surname: "Koval"}},
			{Language: "uk", Original: true, Parts: genealogy.Parts{
				GivenName: "Олена", Patronymic: "Іванівна", Surname: "Коваль", Prefix: "пані", Suffix: "молодша",
			}},
			{Language: "en", FullName: "Helen Koval"},
		}},
	}}
}

func TestPersonIsTheSameAfterSaving(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	male, female, other := "male", "female", "other"
	for name, values := range map[string]genealogy.NewPersonValues{
		"GEN-040: names with all parts": olena(),
		"GEN-040: no name":              {},
		"GEN-019: male":                 {Sex: &male},
		"GEN-019: female":               {Sex: &female},
		"GEN-019: other":                {Sex: &other},
		"GEN-019: no sex":               {Names: olena().Names},
	} {
		t.Run(name, func(t *testing.T) {
			want := f.add(t, tree, values)
			got, err := f.people.Get(t.Context(), f.user, tree, want.ID)
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Errorf("person = %+v, %v, want %+v", got, err, want)
			}
		})
	}
	// The sex that was left out is no row, and not a value such as "unknown".
	if got := f.count(t, "sexes"); got != 4 {
		t.Errorf("%d rows for the sex, want 4", got)
	}
}

// ONT-030
func TestONT030DatabaseRefusesALinkToAnotherTree(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	person := f.add(t, own, olena())
	const (
		addName = "INSERT INTO nothlir.names (tree, id, person, position, status, version, type) VALUES ($1, $2, $3, 10, 'open', 1, 'birth')"
		addForm = "INSERT INTO nothlir.name_forms (tree, name, position, language, script, full_name, original) VALUES ($1, $2, 10, 'en', 'Latn', 'Olena', false)"
		addSex  = "INSERT INTO nothlir.sexes (tree, id, person, status, version, value) VALUES ($1, $2, $3, 'open', 1, 'female')"
	)
	without := f.add(t, own, genealogy.NewPersonValues{})
	tests := []struct {
		name, sql string
		arguments []any
	}{
		{"name", addName, []any{shared.NewID(), person.ID}},
		{"form", addForm, []any{person.Names[0].ID}},
		{"sex", addSex, []any{shared.NewID(), without.ID}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			insert := func(tree shared.ID) error {
				_, err := f.database.Connection(t.Context()).Exec(t.Context(), tt.sql, append([]any{tree}, tt.arguments...)...)
				return err
			}
			var refused *pgconn.PgError
			// 23503 is the code for a broken foreign key.
			if err := insert(another); !errors.As(err, &refused) || refused.Code != "23503" {
				t.Errorf("link to another tree: %v, want a broken foreign key", err)
			}
			// The same row in the right tree is saved, so only the tree was wrong.
			if err := insert(own); err != nil {
				t.Errorf("link in one tree: %v", err)
			}
		})
	}
}

// MAP-003
func TestMAP003PersonIsFoundOnlyInTheirTreeAndByAMember(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	person := f.add(t, own, olena())
	tests := []struct {
		name               string
		user, tree, person shared.ID
	}{
		{"stranger", shared.NewID(), own, person.ID},
		{"another tree", f.user, another, person.ID},
		{"unknown tree", f.user, shared.NewID(), person.ID},
		{"unknown person", f.user, own, shared.NewID()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The errors are compared with ==, because a wrapped one could say more.
			if got, err := f.people.Get(t.Context(), tt.user, tt.tree, tt.person); err != genealogy.ErrNotFound {
				t.Errorf("person = %+v, %v, want %v", got, err, genealogy.ErrNotFound)
			}
		})
	}
	if _, err := f.people.Add(t.Context(), shared.NewID(), own, olena()); err != genealogy.ErrNotFound {
		t.Errorf("a stranger adds a person: %v, want %v", err, genealogy.ErrNotFound)
	}
	if got := f.count(t, "people"); got != 1 {
		t.Errorf("%d people, want 1", got)
	}
}

// MAP-006
func TestMAP006AddingAPersonHasOneRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, olena())
	type record struct {
		User    shared.ID
		Command string
		Subject shared.ID
		Before  map[string]any
	}
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(),
		"SELECT changed_by, command, subject, before FROM nothlir.changes WHERE tree = $1 AND command <> 'create_tree'", tree)
	got, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if want := []record{{User: f.user, Command: "add_person", Subject: person.ID}}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, %v, want %+v", got, err, want)
	}
}

// MAP-006
func TestMAP006NothingIsSavedWithoutTheRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	if _, err := f.database.Connection(t.Context()).Exec(t.Context(), "ALTER TABLE nothlir.changes RENAME TO broken"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.people.Add(t.Context(), f.user, tree, olena()); err == nil {
		t.Error("adding a person gave no error")
	}
	for _, table := range []string{"people", "names", "name_forms", "sexes", "first_people", "people_lists", "people_list_entries"} {
		if got := f.count(t, table); got != 0 {
			t.Errorf("%s has %d rows, want 0", table, got)
		}
	}
}
