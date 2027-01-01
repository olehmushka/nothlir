package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// nameValues returns a name with one English form.
func nameValues(nameType, fullName string) genealogy.NewNameValues {
	return genealogy.NewNameValues{Type: nameType, Forms: []genealogy.NewForm{{Language: "en", FullName: fullName, Original: true}}}
}

func seen(sex *genealogy.Sex) *genealogy.SeenSex {
	return &genealogy.SeenSex{ID: sex.ID, Version: sex.Version}
}

// isSaved fails if the database has another person than the command returned.
func (f fixture) isSaved(t *testing.T, want genealogy.Person) {
	t.Helper()
	got, err := f.people.Get(t.Context(), f.user, want.Tree, want.ID)
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("saved = %+v, %v, want %+v", got, err, want)
	}
}

// GEN-041
func TestGEN041MarriedNameIsAddedToTheBirthName(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{nameValues("birth", "Olena Koval")}})
	changed, err := f.people.AddName(t.Context(), f.user, person.Tree, person.ID, nameValues("married", "Olena Bondar"))
	if err != nil {
		t.Fatal(err)
	}
	if len(changed.Names) != 2 || !reflect.DeepEqual(changed.Names[0], person.Names[0]) {
		t.Fatalf("names = %+v, want the birth name and one more", changed.Names)
	}
	if got := changed.Names[1]; got.Type != genealogy.Married || got.Version != 1 || got.In("en").FullName != "Olena Bondar" {
		t.Errorf("new name = %+v", got)
	}
	if main, _ := changed.MainName(); main.ID != person.Names[0].ID {
		t.Errorf("main name = %+v, want the birth name", main)
	}
	f.isSaved(t, changed)
}

// ONT-040
func TestONT040FormsAreAddedChangedAndRemoved(t *testing.T) {
	f := open(t)
	ukrainian := genealogy.NewForm{Language: "uk", FullName: "Олена Коваль", Original: true}
	english := genealogy.NewForm{Language: "en", Parts: genealogy.Parts{GivenName: "Olena", Surname: "Koval"}}
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{{Type: "birth", Forms: []genealogy.NewForm{ukrainian}}}})
	id := person.Names[0].ID

	corrected := english
	corrected.Parts.Patronymic = "Ivanivna"
	copied, original := ukrainian, corrected
	copied.Original, original.Original = false, true
	for version, step := range []struct {
		about string
		forms []genealogy.NewForm
	}{
		{"a form is added", []genealogy.NewForm{ukrainian, english}},
		{"a form is changed", []genealogy.NewForm{ukrainian, corrected}},
		{"another form is the original", []genealogy.NewForm{copied, original}},
		{"a form is removed", []genealogy.NewForm{original}},
	} {
		changed, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, id, int64(version+1),
			genealogy.NewNameValues{Type: "birth", Forms: step.forms})
		if err != nil {
			t.Fatalf("%s: %v", step.about, err)
		}
		want, err := genealogy.NewName("birth", step.forms)
		if err != nil {
			t.Fatal(err)
		}
		want.ID, want.Version = id, int64(version+2)
		if !reflect.DeepEqual(changed.Names, []genealogy.Name{want}) {
			t.Errorf("%s: names = %+v, want %+v", step.about, changed.Names, want)
		}
		f.isSaved(t, changed)
		person = changed
	}

	_, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, id, 5, genealogy.NewNameValues{Type: "birth"})
	if !errors.Is(err, genealogy.ErrNoForm) {
		t.Errorf("removing the last form: %v, want %v", err, genealogy.ErrNoForm)
	}
	f.isSaved(t, person)
}

// GEN-019
func TestGEN019SexIsSetChangedAndCleared(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{})
	male, female := "male", "female"
	var before *genealogy.SeenSex
	for _, step := range []struct {
		value   *string
		version int64
	}{{&male, 1}, {&female, 2}, {nil, 0}, {&female, 1}} {
		changed, err := f.people.ChangeSex(t.Context(), f.user, person.Tree, person.ID, before, step.value)
		if err != nil {
			t.Fatal(err)
		}
		f.isSaved(t, changed)
		before = nil
		if step.value == nil {
			if changed.Sex != nil {
				t.Errorf("sex = %+v, want none", changed.Sex)
			}
			continue
		}
		if changed.Sex == nil || string(changed.Sex.Value) != *step.value || changed.Sex.Version != step.version {
			t.Fatalf("sex = %+v, want %s with version %d", changed.Sex, *step.value, step.version)
		}
		before = seen(changed.Sex)
	}
}

// MAP-009
func TestMAP009OldVersionOfANameIsRefused(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), olena())
	id := person.Names[1].ID
	newer, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, id, 1, nameValues("birth", "Olena Melnyk"))
	if err != nil {
		t.Fatal(err)
	}
	for _, version := range []int64{0, 1, 3} {
		got, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, id, version, nameValues("birth", "Olena Lysenko"))
		if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, newer) {
			t.Errorf("version %d = %+v, %v, want the newer person and %v", version, got, err, genealogy.ErrChanged)
		}
	}
	f.isSaved(t, newer)
}

// MAP-009
func TestMAP009OldSexIsRefused(t *testing.T) {
	f := open(t)
	male, female, other := "male", "female", "other"
	change := func(person genealogy.Person, seen *genealogy.SeenSex, value *string) genealogy.Person {
		t.Helper()
		changed, err := f.people.ChangeSex(t.Context(), f.user, person.Tree, person.ID, seen, value)
		if err != nil {
			t.Fatal(err)
		}
		return changed
	}
	tree := f.tree(t)
	without := f.add(t, tree, genealogy.NewPersonValues{})
	first := change(without, nil, &male)
	second := change(first, seen(first.Sex), &female)
	cleared := change(second, seen(second.Sex), nil)
	// The sex is set again, so it has the version 1 a second time. But it is another claim.
	again := change(cleared, nil, &female)

	for _, tt := range []struct {
		name    string
		current genealogy.Person
		seen    *genealogy.SeenSex
	}{
		{"no sex was seen", again, nil},
		{"the sex was cleared and set again", again, seen(first.Sex)},
		{"a version that does not exist", again, &genealogy.SeenSex{ID: again.Sex.ID, Version: 2}},
	} {
		for _, value := range []*string{&other, nil} {
			got, err := f.people.ChangeSex(t.Context(), f.user, tree, without.ID, tt.seen, value)
			if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, tt.current) {
				t.Errorf("%s: %+v, %v, want the newer person and %v", tt.name, got, err, genealogy.ErrChanged)
			}
		}
	}
	f.isSaved(t, again)

	cleared = change(again, seen(again.Sex), nil)
	got, err := f.people.ChangeSex(t.Context(), f.user, tree, without.ID, seen(again.Sex), &other)
	if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, cleared) {
		t.Errorf("change of a cleared sex: %+v, %v, want no sex and %v", got, err, genealogy.ErrChanged)
	}
}

// during runs the work in a transaction that has locked the person. The other command starts at that time, and must wait.
func (f fixture) during(t *testing.T, person genealogy.Person, work func(context.Context, *postgres.Store) error,
	other func(context.Context) (genealogy.Person, error)) (genealogy.Person, error) {
	t.Helper()
	// Commands that wait for each other forever must fail the test, and not stop it.
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	type result struct {
		person genealogy.Person
		err    error
	}
	done := make(chan result, 1)
	store := postgres.NewStore(f.database)
	err := f.database.InTransaction(ctx, func(inside context.Context) error {
		if _, err := store.PersonForChange(inside, person.Tree, person.ID); err != nil {
			return err
		}
		go func() {
			got, err := other(ctx)
			done <- result{got, err}
		}()
		f.waitForALock(t)
		return work(inside, store)
	})
	if err != nil {
		t.Fatal(err)
	}
	got := <-done
	return got.person, got.err
}

// waitForALock returns when a query in this database waits for a lock of another one.
func (f fixture) waitForALock(t *testing.T) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		var waits bool
		if err := f.database.Connection(t.Context()).QueryRow(t.Context(),
			"SELECT EXISTS (SELECT FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')").Scan(&waits); err != nil {
			t.Error(err)
			return
		}
		if waits {
			return
		}
	}
	t.Error("the second command did not wait for the first one")
}

// MAP-009
func TestMAP009SexSetInTwoWindowsAtTheSameMomentIsAConflict(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{})
	male := "male"
	first := person
	first.Sex = &genealogy.Sex{ID: shared.NewID(), Status: genealogy.Open, Version: 1, Value: genealogy.Female}
	got, err := f.during(t, person, func(ctx context.Context, store *postgres.Store) error {
		return store.SaveSex(ctx, first)
	}, func(ctx context.Context) (genealogy.Person, error) {
		return f.people.ChangeSex(ctx, f.user, person.Tree, person.ID, nil, &male)
	})
	if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got, first) {
		t.Errorf("second change = %+v, %v, want %+v and %v", got, err, first, genealogy.ErrChanged)
	}
	f.isSaved(t, first)
}

// MAP-009
func TestMAP009NameChangedInTwoWindowsAtTheSameMomentIsAConflict(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{nameValues("birth", "Olena Koval")}})
	newer := person.Names[0]
	newer.Type, newer.Version = genealogy.Religious, 2
	got, err := f.during(t, person, func(ctx context.Context, store *postgres.Store) error {
		return store.SaveName(ctx, person.Tree, newer)
	}, func(ctx context.Context) (genealogy.Person, error) {
		return f.people.ChangeName(ctx, f.user, person.Tree, person.ID, newer.ID, 1, nameValues("birth", "Olena Lysenko"))
	})
	if !errors.Is(err, genealogy.ErrChanged) || !reflect.DeepEqual(got.Names, []genealogy.Name{newer}) {
		t.Errorf("second change = %+v, %v, want %+v and %v", got.Names, err, newer, genealogy.ErrChanged)
	}
}

// MAP-009
func TestMAP009TwoWindowsChangeTwoNamesOfOnePerson(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: []genealogy.NewNameValues{
		nameValues("birth", "Olena Koval"), nameValues("married", "Olena Bondar"),
	}})
	// Both windows have read the person before the first change. The names are also added at the same moment.
	commands := []func() error{}
	for i, fullName := range []string{"Olena Melnyk", "Olena Lysenko"} {
		commands = append(commands, func() error {
			_, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, person.Names[i].ID, 1,
				nameValues(string(person.Names[i].Type), fullName))
			return err
		}, func() error {
			_, err := f.people.AddName(t.Context(), f.user, person.Tree, person.ID, nameValues("religious", "Helena"))
			return err
		})
	}
	begin, results := make(chan struct{}), make(chan error, len(commands))
	for _, command := range commands {
		go func() {
			<-begin
			results <- command()
		}()
	}
	close(begin)
	for range commands {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	got, err := f.people.Get(t.Context(), f.user, person.Tree, person.ID)
	if err != nil {
		t.Fatal(err)
	}
	var fullNames []string
	for _, name := range got.Names {
		fullNames = append(fullNames, name.In("en").FullName)
	}
	if want := []string{"Olena Melnyk", "Olena Lysenko", "Helena", "Helena"}; !reflect.DeepEqual(fullNames, want) {
		t.Errorf("names = %v, want %v", fullNames, want)
	}
}

type record struct {
	User    shared.ID
	Command string
	Subject shared.ID
	Before  map[string]any
}

// recordsOf returns the changes of the people in a tree, the oldest first.
func (f fixture) recordsOf(t *testing.T, tree shared.ID) []record {
	t.Helper()
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(),
		"SELECT changed_by, command, subject, before FROM nothlir.changes WHERE tree = $1 AND command <> 'create_tree' ORDER BY changed_at", tree)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// MAP-006
func TestMAP006EveryChangeHasOneRecordWithTheValueBefore(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), genealogy.NewPersonValues{Names: olena().Names[1:]})
	birth := person.Names[0].ID
	male, female := "male", "female"
	done := func(changed genealogy.Person, err error) genealogy.Person {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return changed
	}
	addName := func(values genealogy.NewNameValues) genealogy.Person {
		return done(f.people.AddName(t.Context(), f.user, person.Tree, person.ID, values))
	}
	changeName := func(version int64, values genealogy.NewNameValues) genealogy.Person {
		return done(f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, birth, version, values))
	}
	changeSex := func(seen *genealogy.SeenSex, value *string) genealogy.Person {
		return done(f.people.ChangeSex(t.Context(), f.user, person.Tree, person.ID, seen, value))
	}

	married := addName(nameValues("married", "Olena Bondar")).Names[1].ID
	changeName(1, nameValues("birth", "Olena Melnyk"))
	set := changeSex(nil, &male).Sex
	changed := changeSex(seen(set), &female).Sex
	// The same values again are not a change.
	if got := changeName(2, nameValues("birth", " Olena Melnyk ")).Names[0].Version; got != 2 {
		t.Errorf("version of the same name = %d, want 2", got)
	}
	if got := changeSex(seen(changed), &female).Sex; !reflect.DeepEqual(got, changed) {
		t.Errorf("the same sex = %+v, want %+v", got, changed)
	}
	changeSex(seen(changed), nil)
	changeSex(nil, nil)
	// A refused change has no record.
	if _, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, birth, 1, nameValues("birth", "Olha")); !errors.Is(err, genealogy.ErrChanged) {
		t.Errorf("old version: %v, want %v", err, genealogy.ErrChanged)
	}

	sexBefore := func(value string, version float64) map[string]any {
		return map[string]any{"person": person.ID.String(), "status": "open", "version": version, "value": value}
	}
	want := []record{
		{f.user, "add_person", person.ID, nil},
		{f.user, "add_name", married, nil},
		{f.user, "change_name", birth, map[string]any{
			"person": person.ID.String(), "status": "open", "version": 1.0, "type": "birth", "forms": []any{
				map[string]any{"language": "en", "script": "Latn", "fullName": "Olena Koval", "givenName": "Olena", "surname": "Koval", "original": false},
				map[string]any{"language": "uk", "script": "Cyrl", "fullName": "пані Олена Іванівна Коваль молодша", "givenName": "Олена",
					"patronymic": "Іванівна", "surname": "Коваль", "prefix": "пані", "suffix": "молодша", "original": true},
				map[string]any{"language": "en", "script": "Latn", "fullName": "Helen Koval", "original": false},
			},
		}},
		{f.user, "set_sex", set.ID, nil},
		{f.user, "change_sex", set.ID, sexBefore("male", 1)},
		{f.user, "clear_sex", set.ID, sexBefore("female", 2)},
	}
	if got := f.recordsOf(t, person.Tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// MAP-006
func TestMAP006NoChangeOfAPersonIsSavedWithoutTheRecord(t *testing.T) {
	f := open(t)
	person := f.add(t, f.tree(t), olena())
	if _, err := f.database.Connection(t.Context()).Exec(t.Context(), "ALTER TABLE nothlir.changes RENAME TO broken"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.people.AddName(t.Context(), f.user, person.Tree, person.ID, nameValues("religious", "Helena")); err == nil {
		t.Error("adding a name gave no error")
	}
	if _, err := f.people.ChangeName(t.Context(), f.user, person.Tree, person.ID, person.Names[0].ID, 1, nameValues("birth", "Olha")); err == nil {
		t.Error("changing a name gave no error")
	}
	if _, err := f.people.ChangeSex(t.Context(), f.user, person.Tree, person.ID, seen(person.Sex), nil); err == nil {
		t.Error("clearing the sex gave no error")
	}
	f.isSaved(t, person)
}

// MAP-003
func TestMAP003OnlyAMemberChangesAPersonInTheirTree(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	person, neighbour := f.add(t, own, olena()), f.add(t, own, olena())
	tests := []struct {
		name               string
		user, tree, person shared.ID
	}{
		{"stranger", shared.NewID(), own, person.ID},
		{"another tree", f.user, another, person.ID},
		{"unknown person", f.user, own, shared.NewID()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.people.AddName(t.Context(), tt.user, tt.tree, tt.person, nameValues("birth", "Olha")); err != genealogy.ErrNotFound {
				t.Errorf("add a name: %v, want %v", err, genealogy.ErrNotFound)
			}
			if _, err := f.people.ChangeName(t.Context(), tt.user, tt.tree, tt.person, person.Names[0].ID, 1, nameValues("birth", "Olha")); err != genealogy.ErrNotFound {
				t.Errorf("change a name: %v, want %v", err, genealogy.ErrNotFound)
			}
			if _, err := f.people.ChangeSex(t.Context(), tt.user, tt.tree, tt.person, seen(person.Sex), nil); err != genealogy.ErrNotFound {
				t.Errorf("clear the sex: %v, want %v", err, genealogy.ErrNotFound)
			}
		})
	}
	// The name exists, but it belongs to another person.
	if _, err := f.people.ChangeName(t.Context(), f.user, own, person.ID, neighbour.Names[0].ID, 1, nameValues("birth", "Olha")); err != genealogy.ErrNotFound {
		t.Errorf("change the name of another person: %v, want %v", err, genealogy.ErrNotFound)
	}
	f.isSaved(t, person)
	f.isSaved(t, neighbour)
}
