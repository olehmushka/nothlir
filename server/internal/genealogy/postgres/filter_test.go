package postgres_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// finds checks which people are in the filtered list, and their order.
func (f fixture) finds(t *testing.T, tree shared.ID, start string, want ...genealogy.Person) {
	t.Helper()
	var got, ids []shared.ID
	for _, person := range f.filteredParts(t, tree, start) {
		got = append(got, person.ID)
	}
	for _, person := range want {
		ids = append(ids, person.ID)
	}
	if !slices.Equal(got, ids) {
		t.Errorf("%q finds %v, want %v", start, got, ids)
	}
}

// bornAndMarried is a person with two names. The birth name has a form in two languages.
func bornAndMarried() genealogy.NewPersonValues {
	return genealogy.NewPersonValues{Names: []genealogy.NewNameValues{
		{Type: "birth", Forms: []genealogy.NewForm{
			{Language: "en", Original: true, Parts: genealogy.Parts{GivenName: "Olena", Patronymic: "Petrivna", Surname: "Koval"}},
			{Language: "uk", Parts: genealogy.Parts{GivenName: "Олена", Surname: "Коваль"}},
		}},
		{Type: "married", Forms: []genealogy.NewForm{
			{Language: "en", Original: true, Parts: genealogy.Parts{GivenName: "Olena", Surname: "Bondar"}},
		}},
	}}
}

func TestGEN051EveryFormOfEveryNameIsFoundOnce(t *testing.T) {
	f := open(t)
	tree, another := f.tree(t), f.tree(t)
	olena := f.add(t, tree, bornAndMarried())
	f.add(t, tree, named("Мельник", "Іван"))
	f.add(t, tree, genealogy.NewPersonValues{})
	f.add(t, another, bornAndMarried())
	for _, start := range []string{"bon", "kov", "ole", "KOV", "Koval", "КОВ", "кОвАлЬ", "оле", " kov "} {
		f.finds(t, tree, start, olena)
	}
	// The middle of a name, more than the name, the patronymic and the full name are not the start of a name.
	for _, start := range []string{"oval", "kovalenko", "pet", "olena koval", "x"} {
		f.finds(t, tree, start)
	}
}

// GEN-051: a capital sigma is the same letter as both small ones.
func TestGEN051UpperCaseDoesNotMatterInGreek(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, named("Μυλωνας", ""))
	f.finds(t, tree, "ΜΥΛΩΝΑΣ", person)
}

// GEN-051
func TestGEN051SignsOfLIKEAreOnlySigns(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	percent, under, back := f.add(t, tree, named("%а", "")), f.add(t, tree, named("_а", "")), f.add(t, tree, named(`\а`, ""))
	f.add(t, tree, named("Коваль", "Олена"))
	f.finds(t, tree, "%", percent)
	f.finds(t, tree, "_", under)
	f.finds(t, tree, `\`, back)
	for _, start := range []string{"%о", "К%", "К_", `\К`, `К\`, "_оваль"} {
		f.finds(t, tree, start)
	}
}

// GEN-051
func TestGEN051FilterFollowsTheChangesOfNames(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, named("Коваль", "Олена"))
	f.finds(t, tree, "ков", person)
	var err error
	// The new name is not the main one.
	if person, err = f.people.AddName(t.Context(), f.user, tree, person.ID, named("Бондар", "Олена").Names[0]); err != nil {
		t.Fatal(err)
	}
	f.finds(t, tree, "бон", person)
	if person, err = f.people.ChangeName(t.Context(), f.user, tree, person.ID, person.Names[1].ID, 1, named("Гук", "Олена").Names[0]); err != nil {
		t.Fatal(err)
	}
	f.finds(t, tree, "бон")
	f.finds(t, tree, "гук", person)
	person = f.remove(t, person, 1)
	f.finds(t, tree, "гук")
	f.finds(t, tree, "ков", person)
	// The list is made again for another language.
	f.speaks(t, tree, "en", nil)
	f.finds(t, tree, "ков", person)
}

// GEN-050, GEN-051
func TestGEN050FilteredListHasTheSameOrderAndEachPersonOnce(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	const count = 2*genealogy.ListPartSize + 50
	for i := range count {
		surname := []string{"Коваль", "Бондар", "", "Яременко", "Ґудзь"}[i%5]
		values := named(surname, "Катерина")
		if i%2 == 0 {
			// Two names of this person match.
			values.Names = append(values.Names, named("Кошиченко", "Катерина").Names...)
		}
		f.add(t, tree, values)
	}
	f.add(t, tree, named("Гнат", "Іван"))
	var want []genealogy.ListedPerson
	for _, person := range f.parts(t, tree) {
		if person.Name.Parts.GivenName == "Катерина" {
			want = append(want, person)
		}
	}
	if got := f.filteredParts(t, tree, "к"); len(got) != count || !reflect.DeepEqual(got, want) {
		t.Errorf("the filtered list has %d people, or another order than the whole list, want %d", len(got), count)
	}
}

// An index has a limit for the size of a row, but a name has none.
func TestGEN051VeryLongNameIsFound(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// Each of these letters has 4 bytes, and they don't repeat, so they can't be made much smaller.
	var surname, givenName strings.Builder
	for i := range 1000 {
		surname.WriteRune(rune(0x20000 + i*7919%40000))
		givenName.WriteRune(rune(0x20000 + i*6101%40000))
	}
	person := f.add(t, tree, named(surname.String(), givenName.String()))
	f.finds(t, tree, surname.String(), person)
	f.finds(t, tree, givenName.String()[:40], person)
}

// addInvented adds invented people past the service, with names in two languages.
func (f fixture) addInvented(t *testing.T, tree shared.ID, count int) {
	t.Helper()
	var (
		ids                            []shared.ID
		people                         []shared.ID
		languages, givenNames, surname []string
	)
	for object := range invent.Tree(count, 1) {
		person, ok := object.(invent.Person)
		if !ok {
			continue
		}
		id := shared.NewID()
		ids = append(ids, id)
		for _, form := range person.NameForms {
			people, languages = append(people, id), append(languages, form.Language)
			givenNames, surname = append(givenNames, form.GivenName), append(surname, form.Surname)
		}
	}
	f.execute(t, "INSERT INTO nothlir.people (tree, id, version) SELECT $1, unnest($2::uuid[]), 1", tree, ids)
	f.execute(t, `INSERT INTO nothlir.names (tree, id, person, position, status, version, type)
		SELECT $1, id, id, 0, 'open', 1, 'birth' FROM unnest($2::uuid[]) AS id`, tree, ids)
	f.execute(t, `INSERT INTO nothlir.name_forms (tree, name, position, language, script, full_name, given_name, surname, original)
		SELECT $1, person, CASE language WHEN 'uk' THEN 0 ELSE 1 END, language, CASE language WHEN 'uk' THEN 'Cyrl' ELSE 'Latn' END,
			given_name || ' ' || surname, given_name, surname, language = 'uk'
		FROM unnest($2::uuid[], $3::text[], $4::text[], $5::text[]) AS forms (person, language, given_name, surname)`,
		tree, people, languages, givenNames, surname)
}

func TestMAP007FirstPartOfTheFilteredListIsFast(t *testing.T) {
	const (
		count = 100_000
		limit = 100 * time.Millisecond
		reads = 11
	)
	f := open(t)
	tree := f.tree(t)
	f.addInvented(t, tree, count)
	// The first read makes the list.
	if _, err := f.people.List(t.Context(), f.user, tree, "", nil); err != nil {
		t.Fatal(err)
	}
	// The last surname in the alphabet shows if the people before it are read too.
	for _, start := range []string{"о", "k", "Чайниченко", "Koshychenko"} {
		times := make([]time.Duration, reads)
		for i := range times {
			began := time.Now()
			part, err := f.people.List(t.Context(), f.user, tree, start, nil)
			times[i] = time.Since(began)
			if err != nil || len(part.People) != genealogy.ListPartSize {
				t.Fatalf("%q: %d people, %v", start, len(part.People), err)
			}
		}
		slices.Sort(times)
		t.Logf("%q: fastest %v, middle %v, slowest %v", start, times[0], times[reads/2], times[reads-1])
		// One slow read can come from other work on the computer.
		if times[reads/2] >= limit {
			t.Errorf("%q: the middle time is %v, and the limit is %v", start, times[reads/2], limit)
		}
	}
}

func TestMAP007FilterReadsOnlyThePeopleItFinds(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	f.add(t, tree, named("Яременко", "Олена"))
	if _, err := f.people.List(t.Context(), f.user, tree, "", nil); err != nil {
		t.Fatal(err)
	}
	// The plan must be good before and after PostgreSQL learns about the new rows.
	for _, prepare := range []string{"SELECT", "ANALYZE"} {
		f.execute(t, prepare)
		rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) "+postgres.SelectFilteredPart,
			tree, false, "", "", shared.ID{}, genealogy.ListPartSize+1, "яр")
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		plan := strings.Join(lines, "\n")
		if !strings.Contains(plan, "people_list_names_pkey") || !strings.Contains(plan, "name >= ") {
			t.Errorf("after %s, the names are not read through the index:\n%s", prepare, plan)
		}
		for _, slow := range []string{"Seq Scan", "Rows Removed"} {
			if strings.Contains(plan, slow) {
				t.Errorf("after %s, the plan has %q:\n%s", prepare, slow, plan)
			}
		}
	}
}

// MAP-007: the filter reads the rows of one start of a name. If they are spread over the whole table, it reads almost all
// of it, until PostgreSQL cleans the table. The list is made in batches, so the order must also hold between them.
func TestMAP007NamesOfANewListLieInTheirOrder(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 6000)
	f.parts(t, tree)
	var names, outOfOrder int
	if err := f.database.Connection(t.Context()).QueryRow(t.Context(),
		`SELECT count(*), count(*) FILTER (WHERE name < before)
		FROM (SELECT name, lag(name) OVER (ORDER BY ctid) AS before FROM nothlir.people_list_names)`).Scan(&names, &outOfOrder); err != nil {
		t.Fatal(err)
	}
	if names != 5400 || outOfOrder != 0 {
		t.Errorf("%d of %d names come after a later one, want 0 of 5400", outOfOrder, names)
	}
}
