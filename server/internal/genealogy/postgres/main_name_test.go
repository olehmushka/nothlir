package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// choose makes the name the main one, and fails the test if it is refused.
func (f fixture) choose(t *testing.T, person genealogy.Person, name shared.ID) genealogy.Person {
	t.Helper()
	changed, err := f.people.ChooseMainName(t.Context(), f.user, person.Tree, person.ID, person.Version, name)
	if err != nil {
		t.Fatal(err)
	}
	return changed
}

// remove deletes the name at the index, and fails the test if it is refused.
func (f fixture) remove(t *testing.T, person genealogy.Person, index int) genealogy.Person {
	t.Helper()
	name := person.Names[index]
	changed, err := f.people.DeleteName(t.Context(), f.user, person.Tree, person.ID, name.ID, name.Version)
	if err != nil {
		t.Fatal(err)
	}
	return changed
}

func hasMainName(t *testing.T, person genealogy.Person, want shared.ID) {
	t.Helper()
	if main, ok := person.MainName(); !ok || main.ID != want {
		t.Errorf("main name = %+v, %v, want the name %s", main, ok, want)
	}
}

// twoNames returns a person with a religious name and then a married name, so the religious name is the main one.
func (f fixture) twoNames(t *testing.T) genealogy.Person {
	t.Helper()
	return f.add(t, f.tree(t), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{
		nameValues("religious", "Helena"), nameValues("married", "Olena Bondar"),
	}})
}

// GEN-015
func TestGEN015ChosenNameStaysTheMainOne(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	hasMainName(t, person, person.Names[0].ID)
	married := person.Names[1].ID
	chosen := f.choose(t, person, married)
	hasMainName(t, chosen, married)
	f.isSaved(t, chosen)

	withBirth, err := f.people.AddName(t.Context(), f.user, person.Tree, person.ID, nameValues("birth", "Olena Koval"))
	if err != nil {
		t.Fatal(err)
	}
	hasMainName(t, withBirth, married)
	f.isSaved(t, withBirth)

	another := f.choose(t, withBirth, person.Names[0].ID)
	hasMainName(t, another, person.Names[0].ID)
	f.isSaved(t, another)
}

// GEN-015
func TestGEN015RuleIsUsedAgainAfterTheChosenNameIsDeleted(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	chosen := f.choose(t, person, person.Names[1].ID)
	deleted := f.remove(t, chosen, 1)
	if !reflect.DeepEqual(deleted.Names, person.Names[:1]) {
		t.Errorf("names = %+v, want only the religious name", deleted.Names)
	}
	hasMainName(t, deleted, person.Names[0].ID)
	f.isSaved(t, deleted)

	// A birth name is the main one again, because there is no choice.
	withBirth, err := f.people.AddName(t.Context(), f.user, person.Tree, person.ID, nameValues("birth", "Olena Koval"))
	if err != nil {
		t.Fatal(err)
	}
	hasMainName(t, withBirth, withBirth.Names[1].ID)
}

// GEN-015
func TestGEN015ChoiceStaysWhenAnotherNameIsDeleted(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	chosen := f.choose(t, person, person.Names[1].ID)
	deleted := f.remove(t, chosen, 0)
	if deleted.Version != chosen.Version {
		t.Errorf("version = %d, want %d, because the choice is the same", deleted.Version, chosen.Version)
	}
	hasMainName(t, deleted, person.Names[1].ID)
	f.isSaved(t, deleted)
}

// GEN-015: the database itself refuses a main name that is not a name of the person.
func TestGEN015DatabaseRefusesTheNameOfAnotherPerson(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	neighbour := f.add(t, person.Tree, olena())
	save := func(name shared.ID) error {
		_, err := f.database.Connection(t.Context()).Exec(t.Context(),
			"UPDATE nothlir.people SET main_name = $3 WHERE tree = $1 AND id = $2", person.Tree, person.ID, name)
		return err
	}
	var refused *pgconn.PgError
	// 23503 is the code for a broken foreign key.
	if err := save(neighbour.Names[0].ID); !errors.As(err, &refused) || refused.Code != "23503" {
		t.Errorf("name of another person: %v, want a broken foreign key", err)
	}
	if err := save(person.Names[0].ID); err != nil {
		t.Errorf("name of the same person: %v", err)
	}
}

// GEN-040
func TestGEN040LastNameIsDeleted(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: olena().Names[1:]})
	deleted := f.remove(t, f.choose(t, person, person.Names[0].ID), 0)
	if main, ok := deleted.MainName(); ok || len(deleted.Names) != 0 {
		t.Errorf("names = %+v, main name = %+v, want none", deleted.Names, main)
	}
	f.isSaved(t, deleted)
	if got := f.count(t, "name_forms"); got != 0 {
		t.Errorf("%d forms are left, want 0", got)
	}
}

// MAP-009
func TestMAP009OldChoiceIsRefused(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	religious, married := person.Names[0].ID, person.Names[1].ID
	newer := f.choose(t, person, married)
	for _, version := range []int64{0, 1, 3} {
		got, err := f.people.ChooseMainName(t.Context(), f.user, person.Tree, person.ID, version, religious)
		if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, newer) {
			t.Errorf("version %d = %+v, %v, want the newer person and %v", version, got, err, genealogy.ErrChanged)
		}
	}
	f.isSaved(t, newer)

	// Deleting the chosen name also changes the choice.
	deleted := f.remove(t, newer, 1)
	got, err := f.people.ChooseMainName(t.Context(), f.user, person.Tree, person.ID, newer.Version, religious)
	if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, deleted) {
		t.Errorf("after the delete = %+v, %v, want the newer person and %v", got, err, genealogy.ErrChanged)
	}
	f.isSaved(t, deleted)
}

// MAP-009
func TestMAP009OldDeleteIsRefused(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	id := person.Names[1].ID
	newer, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, id, 1, nameValues("married", "Olena Melnyk"))
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []int64{0, 1, 3} {
		got, err := f.people.DeleteName(t.Context(), f.user, person.Tree, person.ID, id, version)
		if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, newer) {
			t.Errorf("version %d = %+v, %v, want the newer person and %v", version, got, err, genealogy.ErrChanged)
		}
	}
	f.isSaved(t, newer)
}

// MAP-009
func TestMAP009ChoicesInTwoWindowsAtTheSameMomentAreAConflict(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	first := person
	first.Version, first.ChosenName = 2, &person.Names[1].ID
	got, err := f.during(t, person, func(ctx context.Context, store *postgres.Store) error {
		return store.SaveMainName(ctx, first)
	}, func(ctx context.Context) (genealogy.Person, error) {
		return f.people.ChooseMainName(ctx, f.user, person.Tree, person.ID, 1, person.Names[0].ID)
	})
	if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, first) {
		t.Errorf("second choice = %+v, %v, want %+v and %v", got, err, first, genealogy.ErrChanged)
	}
	f.isSaved(t, first)
}

// MAP-006
func TestMAP006ChoiceAndDeleteHaveOneRecordWithTheValueBefore(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), olena())
	married, birth := person.Names[0].ID, person.Names[1].ID
	chosen := f.choose(t, person, married)
	// The same choice again is not a change.
	if again := f.choose(t, chosen, married); !reflect.DeepEqual(again, chosen) {
		t.Errorf("the same choice = %+v, want %+v", again, chosen)
	}
	// A refused change has no record.
	if _, err := f.people.ChooseMainName(t.Context(), f.user, person.Tree, person.ID, 1, birth); !errors.Is(err, genealogy.ErrChanged) {
		t.Errorf("old choice: %v, want %v", err, genealogy.ErrChanged)
	}
	chosen = f.choose(t, chosen, birth)
	deleted := f.remove(t, chosen, 1)
	f.remove(t, deleted, 0)

	want := []record{
		{f.user, "add_person", person.ID, nil},
		{f.user, "choose_main_name", person.ID, map[string]any{"version": 1.0}},
		{f.user, "choose_main_name", person.ID, map[string]any{"version": 2.0, "mainName": married.String()}},
		{f.user, "delete_name", birth, map[string]any{
			"person": person.ID.String(), "status": "open", "version": 1.0, "type": "birth", "index": 1.0, "chosen": true, "forms": []any{
				map[string]any{"language": "en", "script": "Latn", "fullName": "Olena Koval", "givenName": "Olena", "surname": "Koval", "original": false},
				map[string]any{"language": "uk", "script": "Cyrl", "fullName": "пані Олена Іванівна Коваль молодша", "givenName": "Олена",
					"patronymic": "Іванівна", "surname": "Коваль", "prefix": "пані", "suffix": "молодша", "original": true},
				map[string]any{"language": "en", "script": "Latn", "fullName": "Helen Koval", "original": false},
			},
		}},
		{f.user, "delete_name", married, map[string]any{
			"person": person.ID.String(), "status": "open", "version": 1.0, "type": "married", "index": 0.0, "chosen": false, "forms": []any{
				map[string]any{"language": "uk", "script": "Cyrl", "fullName": "Олена Бондар", "original": true},
			},
		}},
	}
	if got := f.recordsOf(t, person.Tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// MAP-006
func TestMAP006NoChoiceOrDeleteIsSavedWithoutTheRecord(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	person = f.choose(t, person, person.Names[1].ID)
	if _, err := f.database.Connection(t.Context()).Exec(t.Context(), "ALTER TABLE nothlir.changes RENAME TO broken"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.people.ChooseMainName(t.Context(), f.user, person.Tree, person.ID, person.Version, person.Names[0].ID); err == nil {
		t.Error("choosing the main name gave no error")
	}
	if _, err := f.people.DeleteName(t.Context(), f.user, person.Tree, person.ID, person.Names[1].ID, 1); err == nil {
		t.Error("deleting a name gave no error")
	}
	f.isSaved(t, person)
}

// MAP-003
func TestMAP003OnlyAMemberChoosesAndDeletesANameOfThePerson(t *testing.T) {
	f := open(t)
	person := f.twoNames(t)
	neighbour, another := f.add(t, person.Tree, olena()), f.tree(t)
	for _, tt := range []struct {
		about                    string
		user, tree, person, name shared.ID
	}{
		{"stranger", shared.NewID(), person.Tree, person.ID, person.Names[0].ID},
		{"another tree", f.user, another, person.ID, person.Names[0].ID},
		{"unknown person", f.user, person.Tree, shared.NewID(), person.Names[0].ID},
		{"unknown name", f.user, person.Tree, person.ID, shared.NewID()},
		{"name of another person", f.user, person.Tree, person.ID, neighbour.Names[0].ID},
	} {
		if _, err := f.people.ChooseMainName(t.Context(), tt.user, tt.tree, tt.person, 1, tt.name); err != genealogy.ErrNotFound {
			t.Errorf("%s: choose = %v, want %v", tt.about, err, genealogy.ErrNotFound)
		}
		if _, err := f.people.DeleteName(t.Context(), tt.user, tt.tree, tt.person, tt.name, 1); err != genealogy.ErrNotFound {
			t.Errorf("%s: delete = %v, want %v", tt.about, err, genealogy.ErrNotFound)
		}
	}
	f.isSaved(t, person)
	f.isSaved(t, neighbour)
}
