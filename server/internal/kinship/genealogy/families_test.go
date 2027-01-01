package genealogy_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	genealogypostgres "github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	genealogytrees "github.com/olehmushka/nothlir/server/internal/genealogy/trees"
	"github.com/olehmushka/nothlir/server/internal/kinship"
	kinshipgenealogy "github.com/olehmushka/nothlir/server/internal/kinship/genealogy"
	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	treespostgres "github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

// fixture has the real services of the three contexts on one real database, and one tree with people who are known by name.
type fixture struct {
	kinship    *kinship.Service
	people     *genealogy.Service
	trees      *trees.Service
	user, tree shared.ID
	ids        map[string]shared.ID
	names      map[shared.ID]string
}

func open(t *testing.T) fixture {
	t.Helper()
	database, err := platform.New(postgrestest.Create(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	treeStore, store := treespostgres.NewStore(database), genealogypostgres.NewStore(database)
	f := fixture{trees: trees.NewService(treeStore, treeStore, database), user: shared.NewID()}
	f.people = genealogy.NewService(store, store, database, genealogytrees.NewAccess(f.trees))
	f.kinship = kinship.NewService(kinshipgenealogy.NewFamilies(f.people), f.trees)
	second := "en"
	tree, err := f.trees.Create(t.Context(), f.user, "Koval", "uk", &second)
	if err != nil {
		t.Fatal(err)
	}
	f.tree, f.ids, f.names = tree.ID, map[string]shared.ID{}, map[shared.ID]string{}
	return f
}

// add saves a person whose original name is in English. The Ukrainian one is left out when it is empty.
func (f fixture) add(t *testing.T, name, ukrainian, sex string) {
	t.Helper()
	forms := []genealogy.NewForm{{Language: "en", FullName: name, Original: true}}
	if ukrainian != "" {
		forms = append(forms, genealogy.NewForm{Language: "uk", FullName: ukrainian})
	}
	person, err := f.people.Add(t.Context(), f.user, f.tree, genealogy.NewPersonValues{
		Names: []genealogy.NewNameValues{{Type: "birth", Forms: forms}}, Sex: &sex,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.ids[name], f.names[person.ID] = person.ID, name
}

func (f fixture) link(t *testing.T, kind, parent string, children ...string) {
	t.Helper()
	for _, child := range children {
		_, err := f.people.AddParentage(t.Context(), f.user, f.tree, f.ids[child], genealogy.NewParentageValues{Parent: f.ids[parent], Kind: kind})
		if err != nil {
			t.Fatalf("%s is a parent of %s: %v", parent, child, err)
		}
	}
}

func (f fixture) unite(t *testing.T, one, other string) {
	t.Helper()
	if _, err := f.people.AddUnion(t.Context(), f.user, f.tree, f.ids[one], genealogy.NewUnionValues{Partner: f.ids[other]}); err != nil {
		t.Fatalf("%s and %s: %v", one, other, err)
	}
}

func (f fixture) view(t *testing.T, centre string) kinship.View {
	t.Helper()
	view, err := f.kinship.TreeView(t.Context(), f.user, f.tree, f.ids[centre])
	if err != nil {
		t.Fatal(err)
	}
	return view
}

// generations returns the generation of each person in the view. It fails the test if someone is there twice.
func (f fixture) generations(t *testing.T, view kinship.View) map[string]int {
	t.Helper()
	generations := map[string]int{}
	for _, person := range view.People {
		generations[f.names[person.ID]] = person.Generation
	}
	if len(generations) != len(view.People) {
		t.Errorf("%d people are in the view, but only %d different ones", len(view.People), len(generations))
	}
	return generations
}

// twoFamilies enters the family in ONT-027. A second birth parent makes the two parents a couple (GEN-012).
func twoFamilies(t *testing.T) fixture {
	t.Helper()
	f := open(t)
	for _, name := range []string{"Alice", "Ann", "Elizabeth", "Nicole"} {
		f.add(t, name, "", "female")
	}
	for _, name := range []string{"Bob", "Chen", "Kevin", "Antony", "David"} {
		f.add(t, name, "", "male")
	}
	f.link(t, "birth", "Alice", "Chen", "Ann")
	f.link(t, "birth", "Bob", "Chen", "Ann")
	f.link(t, "birth", "Kevin", "Antony", "Nicole")
	f.link(t, "birth", "Elizabeth", "Antony", "Nicole")
	f.unite(t, "Chen", "Nicole")
	f.unite(t, "Ann", "Antony")
	f.unite(t, "Ann", "David")
	return f
}

// KIN-020, ONT-027
func TestKIN020ONT027EachOfTheNinePeopleComesOnce(t *testing.T) {
	f := twoFamilies(t)
	view := f.view(t, "Ann")
	want := map[string]int{
		"Alice": -1, "Bob": -1, "Kevin": -1, "Elizabeth": -1, "Ann": 0, "Antony": 0, "David": 0, "Chen": 0, "Nicole": 0,
	}
	if got := f.generations(t, view); !maps.Equal(got, want) {
		t.Errorf("generations = %v, want %v", got, want)
	}
	parentages, unions := map[shared.ID]bool{}, map[shared.ID]bool{}
	for _, link := range view.Parentages {
		parentages[link.ID] = true
	}
	for _, union := range view.Unions {
		unions[union.ID] = true
	}
	if len(view.Unions) != 5 || len(unions) != 5 || len(view.Parentages) != 8 || len(parentages) != 8 {
		t.Errorf("%d unions and %d parentages, want 5 and 8 different ones", len(view.Unions), len(view.Parentages))
	}
	if f.names[view.People[0].ID] != "Ann" {
		t.Errorf("the first person is %s, want Ann", f.names[view.People[0].ID])
	}
}

// KIN-022
func TestKIN022BothPartnersComeAndEachChildWithTheirParents(t *testing.T) {
	f := twoFamilies(t)
	f.add(t, "Leo", "", "male")
	f.add(t, "Maya", "", "female")
	f.link(t, "birth", "Ann", "Leo", "Maya")
	f.link(t, "birth", "Antony", "Leo")
	f.link(t, "birth", "David", "Maya")
	f.link(t, "adoptive", "David", "Leo")
	view := f.view(t, "Ann")
	var partners []string
	for _, union := range view.Unions {
		if at := slices.Index(union.Partners[:], f.ids["Ann"]); at >= 0 {
			partners = append(partners, f.names[union.Partners[1-at]])
		}
	}
	slices.Sort(partners)
	if !slices.Equal(partners, []string{"Antony", "David"}) {
		t.Errorf("partners of Ann = %v, want Antony and David", partners)
	}
	for child, want := range map[string][]string{
		"Leo": {"adoptive David", "birth Ann", "birth Antony"}, "Maya": {"birth Ann", "birth David"},
	} {
		var got []string
		for _, link := range view.Parentages {
			if link.Child == f.ids[child] {
				got = append(got, string(link.Kind)+" "+f.names[link.Parent])
			}
		}
		slices.Sort(got)
		if !slices.Equal(got, want) {
			t.Errorf("parents of %s = %v, want %v", child, got, want)
		}
	}
	if got := f.generations(t, view); got["Leo"] != 1 || got["Maya"] != 1 {
		t.Errorf("generations = %v, want the children of Ann in 1", got)
	}
}

// KIN-029
func TestKIN029UncleAndNieceAreInOneRow(t *testing.T) {
	f := open(t)
	f.add(t, "Alice", "", "female")
	f.add(t, "Bob", "", "male")
	f.add(t, "Chen", "", "male")
	f.add(t, "Nina", "", "female")
	f.link(t, "birth", "Alice", "Bob", "Chen")
	f.link(t, "birth", "Chen", "Nina")
	f.unite(t, "Bob", "Nina")
	if got, want := f.generations(t, f.view(t, "Nina")), map[string]int{"Alice": -2, "Chen": -1, "Bob": 0, "Nina": 0}; !maps.Equal(got, want) {
		t.Errorf("generations = %v, want %v", got, want)
	}
}

// The simple tree of E003 ends after three links.
func TestPersonFourLinksAwayIsNotInTheView(t *testing.T) {
	f := open(t)
	line := []string{"Ann", "Bob", "Chen", "David", "Emma"}
	for _, name := range line {
		f.add(t, name, "", "other")
	}
	for i, parent := range line[1:] {
		f.link(t, "birth", parent, line[i])
	}
	view := f.view(t, "Ann")
	if got, want := f.generations(t, view), map[string]int{"Ann": 0, "Bob": -1, "Chen": -2, "David": -3}; !maps.Equal(got, want) {
		t.Errorf("generations = %v, want %v", got, want)
	}
	// A link to someone who is not in the view would lead nowhere.
	if len(view.Parentages) != 3 {
		t.Errorf("%d parentages, want 3", len(view.Parentages))
	}
}

// ONT-022
func TestONT022AdoptiveParentsOfEachOtherAreInTheView(t *testing.T) {
	f := open(t)
	f.add(t, "Ann", "", "female")
	f.add(t, "Bob", "", "male")
	f.link(t, "adoptive", "Ann", "Bob")
	f.link(t, "adoptive", "Bob", "Ann")
	view := f.view(t, "Ann")
	if got := f.generations(t, view); len(got) != 2 || got["Ann"] != 0 || len(view.Parentages) != 2 {
		t.Errorf("generations = %v with %d parentages, want two people, Ann in 0, and 2", got, len(view.Parentages))
	}
}

// KIN-024
func TestKIN024EachNameComesInBothLanguages(t *testing.T) {
	f := open(t)
	f.add(t, "Olena Koval", "Олена Коваль", "female")
	f.add(t, "Bob", "", "male")
	f.unite(t, "Olena Koval", "Bob")
	view := f.view(t, "Olena Koval")
	if olena := view.People[0]; olena.Name == nil || olena.SecondName == nil ||
		olena.Name.FullName != "Олена Коваль" || olena.SecondName.FullName != "Olena Koval" || olena.Sex != "female" {
		t.Errorf("person = %+v, want a woman with the names Олена Коваль and Olena Koval", olena)
	}
	if bob := view.People[1]; bob.Name == nil || bob.Name.FullName != "Bob" || bob.SecondName != nil {
		t.Errorf("person = %+v, want only the name Bob", bob)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingThingsGiveTheSameAnswer(t *testing.T) {
	f := open(t)
	f.add(t, "Ann", "", "female")
	other, err := f.trees.Create(t.Context(), f.user, "Bondar", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, ask := range map[string][3]shared.ID{
		"stranger":       {shared.NewID(), f.tree, f.ids["Ann"]},
		"missing tree":   {f.user, shared.NewID(), f.ids["Ann"]},
		"missing person": {f.user, f.tree, shared.NewID()},
		"another tree":   {f.user, other.ID, f.ids["Ann"]},
	} {
		// The errors are compared with ==, because a wrapped one could say more.
		if view, err := f.kinship.TreeView(t.Context(), ask[0], ask[1], ask[2]); err != kinship.ErrNotFound || len(view.People) != 0 {
			t.Errorf("%s: %+v, %v, want %v", name, view, err, kinship.ErrNotFound)
		}
	}
}
