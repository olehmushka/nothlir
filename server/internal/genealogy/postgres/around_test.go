package postgres_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func (f fixture) around(t *testing.T, tree, person shared.ID, limit int) genealogy.Surroundings {
	t.Helper()
	around, err := f.people.Around(t.Context(), f.user, tree, person, limit)
	if err != nil {
		t.Fatal(err)
	}
	return around
}

// idsAround returns the people in the order of the answer.
func idsAround(around genealogy.Surroundings) []shared.ID {
	var ids []shared.ID
	for _, person := range around.People {
		ids = append(ids, person.ID)
	}
	return ids
}

func TestPeopleAroundComeWithAllLinksBetweenThem(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// Ann is a child of Bob, who is a child of Chen, who is a partner of Dina, who is a child of Emma.
	ann, bob, chen := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "")
	dina, emma := f.someone(t, tree, ""), f.someone(t, tree, "")
	annBob := f.linked(t, tree, ann, bob, "birth")
	bobChen := f.linked(t, tree, bob, chen, "adoptive")
	f.linked(t, tree, dina, emma, "birth")
	couple := f.united(t, tree, chen, dina, "marriage")
	// Nobody needs this link to reach Dina, because she is as near through Bob.
	bobDina := f.linked(t, tree, bob, dina, "step")

	for limit, want := range [][]shared.ID{{ann}, {ann, bob}, {ann, bob, chen, dina}, {ann, bob, chen, dina, emma}} {
		got := idsAround(f.around(t, tree, ann, limit))
		if len(got) != len(want) || got[0] != ann {
			t.Errorf("%d links: people = %v, want %v with Ann first", limit, got, want)
		}
		for _, id := range want {
			if !slices.Contains(got, id) {
				t.Errorf("%d links: %s is not in %v", limit, id, got)
			}
		}
	}

	around := f.around(t, tree, ann, 2)
	links := map[shared.ID]genealogy.Parentage{}
	for _, link := range around.Parentages {
		links[link.ID] = link
	}
	want := map[shared.ID]genealogy.Parentage{annBob.ID: annBob, bobChen.ID: bobChen, bobDina.ID: bobDina}
	if len(around.Parentages) != 3 || !reflect.DeepEqual(links, want) {
		t.Errorf("parentages = %+v, want %+v", around.Parentages, want)
	}
	if !reflect.DeepEqual(around.Unions, []genealogy.Union{couple}) {
		t.Errorf("unions = %+v, want %+v", around.Unions, couple)
	}
	if sex := around.People[0].Sex; sex == nil || sex.Value != genealogy.Female {
		t.Errorf("sex of Ann = %+v, want female", sex)
	}
}

// KIN-024
func TestKIN024PeopleAroundHaveNamesInBothLanguages(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	second := "en"
	f.speaks(t, tree, "uk", &second)
	both := f.add(t, tree, olena()).ID
	one := f.add(t, tree, genealogy.NewPersonValues{Names: []genealogy.NewNameValues{nameValues("birth", "Bob")}}).ID
	none := f.someone(t, tree, "")
	f.united(t, tree, both, one, "")
	f.united(t, tree, both, none, "")
	people := map[shared.ID]genealogy.PersonAround{}
	for _, person := range f.around(t, tree, both, 1).People {
		people[person.ID] = person
	}
	if got := people[both]; got.Name == nil || got.SecondName == nil || got.Name.Language != "uk" || got.SecondName.Language != "en" {
		t.Errorf("names = %+v and %+v, want them in uk and en", got.Name, got.SecondName)
	}
	// The same form is not shown twice.
	if got := people[one]; got.Name == nil || got.Name.FullName != "Bob" || got.SecondName != nil {
		t.Errorf("names = %+v and %+v, want only Bob", got.Name, got.SecondName)
	}
	if got := people[none]; got.ID != none || got.Name != nil || got.SecondName != nil {
		t.Errorf("person = %+v, want one without a name", got)
	}
}

// MAP-003
func TestMAP003OnlyAMemberReadsThePeopleAround(t *testing.T) {
	f := open(t)
	tree, other := f.tree(t), f.tree(t)
	ann := f.someone(t, tree, "")
	for name, ask := range map[string][3]shared.ID{
		"stranger":       {shared.NewID(), tree, ann},
		"missing tree":   {f.user, shared.NewID(), ann},
		"missing person": {f.user, tree, shared.NewID()},
		"another tree":   {f.user, other, ann},
	} {
		// The errors are compared with ==, because a wrapped one could say more.
		if around, err := f.people.Around(t.Context(), ask[0], ask[1], ask[2], 3); err != genealogy.ErrNotFound || len(around.People) != 0 {
			t.Errorf("%s: %+v, %v, want %v", name, around, err, genealogy.ErrNotFound)
		}
	}
}

// MAP-007: the links must be found from both of their ends without reading the whole tree.
func TestMAP007LinksAreReadThroughAnIndexInBothDirections(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	const neighbours = `FROM (SELECT tree, id, lead(id) OVER (ORDER BY id) AS next FROM nothlir.people) AS people WHERE next IS NOT NULL`
	f.execute(t, `INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
		SELECT tree, gen_random_uuid(), id, next, 'open', 1, 'birth' `+neighbours)
	f.execute(t, `INSERT INTO nothlir.unions (tree, id, first_partner, second_partner)
		SELECT tree, gen_random_uuid(), id, next `+neighbours)
	f.execute(t, `INSERT INTO nothlir.union_kinds (tree, id, of_union, status, version, value)
		SELECT tree, gen_random_uuid(), id, 'open', 1, 'marriage' FROM nothlir.unions`)
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "SELECT id FROM nothlir.people ORDER BY id LIMIT 50")
	people, err := pgx.CollectRows(rows, pgx.RowTo[shared.ID])
	if err != nil {
		t.Fatal(err)
	}
	// The plan must be good before and after PostgreSQL learns about the new rows.
	for _, prepare := range []string{"SELECT", "ANALYZE"} {
		f.execute(t, prepare)
		for _, tt := range []struct{ query, one, other string }{
			{postgres.SelectParentagesOf, "child", "parent"},
			{postgres.SelectUnionsOf, "first_partner", "second_partner"},
		} {
			rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (COSTS OFF) "+tt.query, tree, people)
			lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
			if err != nil {
				t.Fatal(err)
			}
			plan := strings.Join(lines, "\n")
			for _, end := range []string{tt.one, tt.other} {
				inIndex := slices.ContainsFunc(lines, func(line string) bool {
					return strings.Contains(line, "Index Cond:") && strings.Contains(line, "("+end+" = wanted.person)")
				})
				if !inIndex {
					t.Errorf("after %s, the links are not read through the index of %s:\n%s", prepare, end, plan)
				}
			}
			if strings.Contains(plan, "Seq Scan on parentages") || strings.Contains(plan, "Seq Scan on unions") {
				t.Errorf("after %s, all links are read:\n%s", prepare, plan)
			}
		}
	}
}
