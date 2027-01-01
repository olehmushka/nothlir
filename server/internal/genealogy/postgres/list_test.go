package postgres_test

import (
	"context"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// named is a person with one birth name in Ukrainian.
func named(surname, givenName string) genealogy.NewPersonValues {
	return genealogy.NewPersonValues{Names: []genealogy.NewNameValues{{Type: "birth", Forms: []genealogy.NewForm{
		{Language: "uk", Original: true, Parts: genealogy.Parts{Surname: surname, GivenName: givenName}},
	}}}}
}

// parts reads the whole list, and checks that each part but the last one is full.
func (f fixture) parts(t *testing.T, tree shared.ID) []genealogy.ListedPerson {
	t.Helper()
	return f.filteredParts(t, tree, "")
}

// filteredParts is like parts, but only for the people with a name that starts with the text.
func (f fixture) filteredParts(t *testing.T, tree shared.ID, start string) []genealogy.ListedPerson {
	t.Helper()
	var (
		people []genealogy.ListedPerson
		after  *genealogy.Place
	)
	for {
		part, err := f.people.List(t.Context(), f.user, tree, start, after)
		if err != nil {
			t.Fatal(err)
		}
		people = append(people, part.People...)
		if part.Next == nil {
			return people
		}
		if len(part.People) != genealogy.ListPartSize {
			t.Fatalf("a part has %d people and is not the last one", len(part.People))
		}
		after = part.Next
	}
}

// shown returns the full names in the order of the list, with the second name after a slash. No name is a "-".
func (f fixture) shown(t *testing.T, tree shared.ID) []string {
	t.Helper()
	var names []string
	for _, person := range f.parts(t, tree) {
		name := "-"
		if person.Name != nil {
			name = person.Name.FullName
		}
		if person.SecondName != nil {
			name += "/" + person.SecondName.FullName
		}
		names = append(names, name)
	}
	return names
}

func (f fixture) shows(t *testing.T, tree shared.ID, want ...string) {
	t.Helper()
	if got := f.shown(t, tree); !slices.Equal(got, want) {
		t.Errorf("list = %q, want %q", got, want)
	}
}

// speaks changes the languages of the tree.
func (f fixture) speaks(t *testing.T, tree shared.ID, mainLanguage string, second *string) {
	t.Helper()
	current, err := f.trees.Get(t.Context(), f.user, tree)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.trees.Change(t.Context(), f.user, tree, current.Version, current.Name, mainLanguage, second); err != nil {
		t.Fatal(err)
	}
}

func (f fixture) execute(t *testing.T, sql string, arguments ...any) {
	t.Helper()
	if _, err := f.database.Connection(t.Context()).Exec(t.Context(), sql, arguments...); err != nil {
		t.Fatal(err)
	}
}

// addMany adds people past the service, as if the list was never made. Every tenth has no name, and the others have one of
// seven surnames.
func (f fixture) addMany(t *testing.T, tree shared.ID, count int) {
	t.Helper()
	f.execute(t, `WITH people AS (
			INSERT INTO nothlir.people (tree, id, version) SELECT $1, gen_random_uuid(), 1 FROM generate_series(1, $2::int) RETURNING id
		), names AS (
			INSERT INTO nothlir.names (tree, id, person, position, status, version, type)
			SELECT $1, id, id, 0, 'open', 1, 'birth' FROM (SELECT id, row_number() OVER () AS number FROM people) WHERE number % 10 <> 0 RETURNING id
		)
		INSERT INTO nothlir.name_forms (tree, name, position, language, script, full_name, surname, original)
		SELECT $1, id, 0, 'uk', 'Cyrl', 'Коваль ' || number % 7, 'Коваль ' || number % 7, true
		FROM (SELECT id, row_number() OVER () AS number FROM names)`, tree, count)
}

func TestGEN050PeopleAreSortedBySurnameAndThenByGivenName(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, values := range []genealogy.NewPersonValues{
		named("", "Ганна"), named("Мельник", "Іван"), named("Коваль", "Яна"), {}, named("Бондар", "Яна"), named("", "Богдан"),
		named("Коваль", "Андрій"), named("коваленко", "Яна"),
	} {
		f.add(t, tree, values)
	}
	f.shows(t, tree, "Яна Бондар", "Яна коваленко", "Андрій Коваль", "Яна Коваль", "Іван Мельник", "-", "Богдан", "Ганна")
}

func TestGEN050UkrainianSurnamesAreInTheOrderOfTheAlphabet(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// The second letters go against the order, so they show if two letters are mixed.
	want := []string{"Гнат", "Гук", "Ґава", "Ґудзь", "Дяк", "Ева", "Ерн", "Єва", "Єнко", "Жук", "Ива", "Ищук", "Івко", "Ізюм", "Їжак", "Їй", "Йов", "Кит"}
	for _, surname := range slices.Backward(want) {
		f.add(t, tree, named(surname, ""))
	}
	f.shows(t, tree, want...)
}

func TestGEN050EachPersonIsInExactlyOnePart(t *testing.T) {
	for _, count := range []int{0, 1, genealogy.ListPartSize, 2*genealogy.ListPartSize + 50} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			f := open(t)
			tree, another := f.tree(t), f.tree(t)
			f.add(t, another, named("Коваль", "Олена"))
			want := map[shared.ID]bool{}
			for range count {
				want[f.add(t, tree, named("Коваль", "Олена")).ID] = true
			}
			people := f.parts(t, tree)
			got := map[shared.ID]bool{}
			for _, person := range people {
				got[person.ID] = true
			}
			if len(people) != count || !reflect.DeepEqual(got, want) {
				t.Errorf("the parts have %d people, and %d different ones, want %d", len(people), len(got), count)
			}
			if again := f.parts(t, tree); !reflect.DeepEqual(again, people) {
				t.Error("the order of equal names is not the same the second time")
			}
		})
	}
}

// GEN-050
func TestGEN050ListFollowsTheMainName(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.add(t, tree, named("Коваль", "Іван"))
	person := f.add(t, tree, genealogy.NewPersonValues{})
	f.shows(t, tree, "Іван Коваль", "-")

	change := func(changed genealogy.Person, err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		person = changed
	}
	change(f.people.AddName(t.Context(), f.user, tree, person.ID, named("Бондар", "Олена").Names[0]))
	f.shows(t, tree, "Олена Бондар", "Іван Коваль")
	change(f.people.AddName(t.Context(), f.user, tree, person.ID, named("Яременко", "Олена").Names[0]))
	f.shows(t, tree, "Олена Бондар", "Іван Коваль")
	change(f.choose(t, person, person.Names[1].ID), nil)
	f.shows(t, tree, "Іван Коваль", "Олена Яременко")
	change(f.people.ChangeName(t.Context(), f.user, tree, person.ID, person.Names[1].ID, 1, named("Гук", "Олена").Names[0]))
	f.shows(t, tree, "Олена Гук", "Іван Коваль")
	change(f.remove(t, person, 1), nil)
	f.shows(t, tree, "Олена Бондар", "Іван Коваль")
	change(f.remove(t, person, 0), nil)
	f.shows(t, tree, "Іван Коваль", "-")
}

// GEN-050, ONT-040
func TestGEN050ListFollowsTheLanguagesOfTheTree(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// In Ukrainian the order is Бондар, Цимбал. In English it is Cymbal, Melnyk.
	bondar := f.add(t, tree, genealogy.NewPersonValues{Names: []genealogy.NewNameValues{{Type: "birth", Forms: []genealogy.NewForm{
		{Language: "uk", Original: true, Parts: genealogy.Parts{Surname: "Бондар"}},
		{Language: "en", Parts: genealogy.Parts{Surname: "Melnyk"}},
	}}}})
	f.add(t, tree, genealogy.NewPersonValues{Names: []genealogy.NewNameValues{{Type: "birth", Forms: []genealogy.NewForm{
		{Language: "uk", Original: true, Parts: genealogy.Parts{Surname: "Цимбал"}},
		{Language: "en", Parts: genealogy.Parts{Surname: "Cymbal"}},
	}}}})
	f.add(t, tree, named("Юрко", ""))
	uk, en := "uk", "en"
	f.shows(t, tree, "Бондар", "Цимбал", "Юрко")
	f.speaks(t, tree, uk, &en)
	// Юрко has no English form, and the original is not shown twice.
	f.shows(t, tree, "Бондар/Melnyk", "Цимбал/Cymbal", "Юрко")

	f.speaks(t, tree, en, &uk)
	// A change before the list is read again must not be lost.
	if _, err := f.people.ChangeName(t.Context(), f.user, tree, bondar.ID, bondar.Names[0].ID, 1, genealogy.NewNameValues{Type: "birth", Forms: []genealogy.NewForm{
		{Language: "uk", Original: true, Parts: genealogy.Parts{Surname: "Бондар"}},
		{Language: "en", Parts: genealogy.Parts{Surname: "Bondar"}},
	}}); err != nil {
		t.Fatal(err)
	}
	f.shows(t, tree, "Юрко", "Bondar/Бондар", "Cymbal/Цимбал")
	// Nobody has a form in this language, so the originals are shown once.
	f.speaks(t, tree, "he", nil)
	f.shows(t, tree, "Бондар", "Цимбал", "Юрко")
}

// GEN-050: the trees that are older than the list have no rows in it.
func TestGEN050ListIsMadeForManyPeopleThatWereThereBefore(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// This is more than is read at once.
	const count = 5100
	f.addMany(t, tree, count)
	people := f.parts(t, tree)
	seen := map[shared.ID]bool{}
	nameless := 0
	for i, person := range people {
		seen[person.ID] = true
		if person.Name == nil {
			nameless++
		} else if nameless > 0 {
			t.Fatalf("person %d has a surname, but comes after people without one", i)
		}
	}
	if len(people) != count || len(seen) != count || nameless != count/10 {
		t.Errorf("%d people, %d different ones, %d without a name, want %d, %d, %d", len(people), len(seen), nameless, count, count, count/10)
	}
}

// An index has a limit for the size of a row, but a name has none.
func TestGEN050VeryLongNameIsSavedAndListed(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// Words that are all different can't be made much smaller.
	var long strings.Builder
	for i := range 5000 {
		fmt.Fprintf(&long, "%x", i*7919)
	}
	for range genealogy.ListPartSize + 1 {
		f.add(t, tree, named("Я"+long.String(), long.String()))
	}
	f.add(t, tree, named("Бондар", ""))
	if got := f.shown(t, tree); len(got) != genealogy.ListPartSize+2 || got[0] != "Бондар" || got[1] != long.String()+" Я"+long.String() {
		t.Errorf("the list has %d people, or the wrong first ones", len(got))
	}
}

// listInBackground reads the list while something else holds a lock, and gives the result when the lock is free.
func (f fixture) listInBackground(ctx context.Context, tree shared.ID) <-chan error {
	done := make(chan error, 1)
	go func() {
		_, err := f.people.List(ctx, f.user, tree, "", nil)
		done <- err
	}()
	return done
}

// GEN-050: making the list waits for a person who is being added or changed at the same moment, so nobody is lost.
func TestGEN050PersonSavedWhileTheListIsMadeIsInIt(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ivan := f.add(t, tree, named("Коваль", "Іван"))
	f.shows(t, tree, "Іван Коваль")
	for _, step := range []struct {
		language string
		work     func(ctx context.Context) error
		want     []string
	}{
		{"en", func(ctx context.Context) error {
			_, err := f.people.Add(ctx, f.user, tree, named("Бондар", "Олена"))
			return err
		}, []string{"Олена Бондар", "Іван Коваль"}},
		{"he", func(ctx context.Context) error {
			_, err := f.people.ChangeName(ctx, f.user, tree, ivan.ID, ivan.Names[0].ID, 1, named("Антоненко", "Іван").Names[0])
			return err
		}, []string{"Іван Антоненко", "Олена Бондар"}},
	} {
		f.speaks(t, tree, step.language, nil)
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		var listed <-chan error
		err := f.database.InTransaction(ctx, func(ctx context.Context) error {
			if err := step.work(ctx); err != nil {
				return err
			}
			// This context has no transaction, so the list is read by another connection.
			listed = f.listInBackground(t.Context(), tree)
			f.waitForALock(t)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := <-listed; err != nil {
			t.Fatal(err)
		}
		cancel()
		f.shows(t, tree, step.want...)
	}
}

// The first person of a tree can be added while the empty list is made for the first time.
func TestGEN050FirstPersonSavedWhileTheListIsMadeIsInIt(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	var listed <-chan error
	err := f.database.InTransaction(t.Context(), func(ctx context.Context) error {
		if _, err := f.people.Add(ctx, f.user, tree, named("Коваль", "Іван")); err != nil {
			return err
		}
		listed = f.listInBackground(t.Context(), tree)
		f.waitForALock(t)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-listed; err != nil {
		t.Fatal(err)
	}
	f.shows(t, tree, "Іван Коваль")
}

// MAP-003
func TestMAP003OnlyAMemberReadsTheList(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.add(t, tree, named("Коваль", "Іван"))
	for name, ids := range map[string][2]shared.ID{
		"stranger":     {shared.NewID(), tree},
		"unknown tree": {f.user, shared.NewID()},
	} {
		// The errors are compared with ==, because a wrapped one could say more.
		if got, err := f.people.List(t.Context(), ids[0], ids[1], "", nil); err != genealogy.ErrNotFound {
			t.Errorf("%s: list = %+v, %v, want %v", name, got, err, genealogy.ErrNotFound)
		}
	}
}

// MAP-007
func TestMAP007PartOfTheListIsReadThroughAnIndex(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	first, err := f.people.List(t.Context(), f.user, tree, "", nil)
	if err != nil {
		t.Fatal(err)
	}
	f.execute(t, "ANALYZE")
	for name, after := range map[string][]any{
		"first part": {false, "", "", shared.ID{}},
		"next part":  {false, first.Next.Surname, first.Next.GivenName, first.Next.Person},
		"last part":  {true, "", "", shared.ID{}},
	} {
		t.Run(name, func(t *testing.T) {
			rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) "+postgres.SelectListPart,
				append(append([]any{tree}, after...), genealogy.ListPartSize+1)...)
			lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				t.Fatal(err)
			}
			plan := strings.Join(lines, "\n")
			if !strings.Contains(plan, "using people_list_entries_order") || !strings.Contains(plan, "Index Cond: ((tree = ") || !strings.Contains(plan, "ROW(") {
				t.Errorf("the list is not read from its place in the index:\n%s", plan)
			}
			for _, slow := range []string{"Seq Scan", "Sort", "Rows Removed by Filter"} {
				if strings.Contains(plan, slow) {
					t.Errorf("the plan has %q:\n%s", slow, plan)
				}
			}
		})
	}
}
