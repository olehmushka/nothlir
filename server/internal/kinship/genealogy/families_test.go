package genealogy_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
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

func (f fixture) relatives(t *testing.T, person string) kinship.Relatives {
	t.Helper()
	relatives, err := f.kinship.Relatives(t.Context(), f.user, f.tree, f.ids[person])
	if err != nil {
		t.Fatal(err)
	}
	return relatives
}

// describe writes a parent as the name and the kinds of all links.
func (f fixture) describe(parent kinship.Parent) string {
	text := f.names[parent.Person]
	for _, link := range parent.Links {
		text += " " + string(link.Kind)
	}
	return text
}

// ONT-020
func TestONT020ParentsComeWithTheKindOfEachLink(t *testing.T) {
	f := twoFamilies(t)
	f.link(t, "genetic", "Bob", "Ann")
	f.link(t, "adoptive", "Kevin", "Ann")
	relatives := f.relatives(t, "Ann")
	var got []string
	for _, parent := range relatives.Parents {
		got = append(got, f.describe(parent))
		for _, link := range parent.Links {
			if link.ID == (shared.ID{}) || link.Status != "open" || link.Version != 1 || link.Child != f.ids["Ann"] || link.Parent != parent.Person {
				t.Errorf("link = %+v, want an open link from Ann to %s with the version 1", link, f.names[parent.Person])
			}
		}
	}
	slices.Sort(got)
	if want := []string{"Alice birth", "Bob birth genetic", "Kevin adoptive"}; !slices.Equal(got, want) {
		t.Errorf("parents = %v, want %v", got, want)
	}
	// The panel changes links, so it needs the version after a change.
	changed := relatives.Parents[slices.IndexFunc(relatives.Parents, func(p kinship.Parent) bool { return p.Person == f.ids["Kevin"] })].Links[0]
	if _, err := f.people.ChangeParentage(t.Context(), f.user, f.tree, f.ids["Ann"], changed.ID, changed.Version, "foster"); err != nil {
		t.Fatal(err)
	}
	changed.Kind, changed.Version = "foster", 2
	if !slices.ContainsFunc(f.relatives(t, "Ann").Parents, func(p kinship.Parent) bool { return slices.Contains(p.Links, changed) }) {
		t.Errorf("no parent has the changed link %+v", changed)
	}
}

// KIN-027
func TestKIN027UnionsComeInOrderAndChildrenWithTheOtherParent(t *testing.T) {
	f := twoFamilies(t)
	for _, name := range []string{"Leo", "Maya", "Nina"} {
		f.add(t, name, "", "other")
	}
	f.link(t, "birth", "Ann", "Leo", "Maya", "Nina")
	f.link(t, "birth", "David", "Maya")
	f.link(t, "birth", "Antony", "Leo")
	f.link(t, "adoptive", "David", "Leo")
	before := f.relatives(t, "Ann")
	marriage := "marriage"
	if _, err := f.people.ChangeUnionKind(t.Context(), f.user, f.tree, before.Partners[1].Union.ID, nil, &marriage); err != nil {
		t.Fatal(err)
	}
	relatives := f.relatives(t, "Ann")
	if len(relatives.Partners) != 2 || relatives.Partners[0].Person != f.ids["Antony"] || relatives.Partners[1].Person != f.ids["David"] {
		t.Fatalf("partners = %+v, want Antony and then David", relatives.Partners)
	}
	if kind := relatives.Partners[0].Union.Kind; kind != nil {
		t.Errorf("kind of the union with Antony = %+v, want not known", kind)
	}
	if kind := relatives.Partners[1].Union.Kind; kind == nil || kind.Value != "marriage" || kind.Version != 1 || kind.Status != "open" || kind.ID == (shared.ID{}) {
		t.Errorf("kind of the union with David = %+v, want an open marriage with the version 1", kind)
	}
	got := map[string][]string{}
	for _, child := range relatives.Children {
		others := []string{}
		for _, parent := range child.OtherParents {
			others = append(others, f.describe(parent))
		}
		slices.Sort(others)
		got[f.names[child.Person]] = others
		if len(child.Links) != 1 || child.Links[0].Parent != f.ids["Ann"] || child.Links[0].Kind != kinship.BirthParent {
			t.Errorf("links of %s = %+v, want one birth link to Ann", f.names[child.Person], child.Links)
		}
	}
	want := map[string][]string{"Leo": {"Antony birth", "David adoptive"}, "Maya": {"David birth"}, "Nina": {}}
	if !maps.EqualFunc(got, want, slices.Equal) {
		t.Errorf("other parents = %v, want %v", got, want)
	}
	var people []string
	for _, person := range relatives.People {
		people = append(people, f.names[person.ID])
	}
	if len(people) == 0 || people[0] != "Ann" {
		t.Fatalf("people = %v, want Ann first", people)
	}
	// Nicole, Kevin and Elizabeth are near, but they are no relatives of these four types.
	slices.Sort(people)
	if want := []string{"Alice", "Ann", "Antony", "Bob", "Chen", "David", "Leo", "Maya", "Nina"}; !slices.Equal(people, want) {
		t.Errorf("people = %v, want %v", people, want)
	}
}

// KIN-004
func TestKIN004HalfAndUnknownSiblingsAreDifferent(t *testing.T) {
	f := open(t)
	for _, name := range []string{"Ann", "Full", "Half", "Unknown", "Adopted", "Mother", "Father", "Other"} {
		f.add(t, name, "", "other")
	}
	f.link(t, "birth", "Mother", "Ann", "Full", "Half", "Unknown")
	f.link(t, "birth", "Father", "Ann", "Full")
	// The other parent of the half-sibling is three links away from Ann.
	f.link(t, "birth", "Other", "Half")
	f.link(t, "adoptive", "Father", "Adopted")
	siblings := func(person string) map[string]string {
		got := map[string]string{}
		for _, sibling := range f.relatives(t, person).Siblings {
			var parents []string
			for _, parent := range sibling.SharedParents {
				text := f.names[parent.Person]
				if parent.Birth {
					text += " birth"
				}
				parents = append(parents, text)
			}
			slices.Sort(parents)
			text := strings.Join(parents, ", ")
			if sibling.BirthParentMissing {
				text += ", one is missing"
			}
			got[f.names[sibling.Person]] = text
		}
		return got
	}
	want := map[string]string{
		"Full": "Father birth, Mother birth", "Half": "Mother birth", "Unknown": "Mother birth, one is missing",
		"Adopted": "Father, one is missing",
	}
	if got := siblings("Ann"); !maps.Equal(got, want) {
		t.Errorf("siblings of Ann = %v, want %v", got, want)
	}
	// Here the parent of the person who was asked about is missing.
	want = map[string]string{
		"Ann": "Mother birth, one is missing", "Full": "Mother birth, one is missing", "Half": "Mother birth, one is missing",
	}
	if got := siblings("Unknown"); !maps.Equal(got, want) {
		t.Errorf("siblings of Unknown = %v, want %v", got, want)
	}
}

// One person can be linked to the same parent in two ways. That is still one birth parent.
func TestKIN004TwoLinksToOneParentAreOneParent(t *testing.T) {
	f := open(t)
	for _, name := range []string{"Ann", "Bob", "Mother", "Father"} {
		f.add(t, name, "", "other")
	}
	f.link(t, "birth", "Mother", "Ann", "Bob")
	f.link(t, "genetic", "Mother", "Ann", "Bob")
	f.link(t, "birth", "Father", "Ann")
	siblings := f.relatives(t, "Ann").Siblings
	if len(siblings) != 1 || len(siblings[0].SharedParents) != 1 || !siblings[0].SharedParents[0].Birth || !siblings[0].BirthParentMissing {
		t.Errorf("siblings = %+v, want Bob once, with one shared birth parent and one missing", siblings)
	}
}

// ONT-022
func TestONT022AdoptiveParentsOfEachOtherAreParentAndChild(t *testing.T) {
	f := open(t)
	f.add(t, "Ann", "", "female")
	f.add(t, "Bob", "", "male")
	f.link(t, "adoptive", "Ann", "Bob")
	f.link(t, "adoptive", "Bob", "Ann")
	got := f.relatives(t, "Ann")
	if len(got.People) != 2 || len(got.Parents) != 1 || len(got.Children) != 1 || len(got.Children[0].OtherParents) != 0 || len(got.Siblings) != 0 {
		t.Errorf("relatives = %+v, want Bob as a parent and as a child", got)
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
		if relatives, err := f.kinship.Relatives(t.Context(), ask[0], ask[1], ask[2]); err != kinship.ErrNotFound || len(relatives.People) != 0 {
			t.Errorf("%s: %+v, %v, want %v", name, relatives, err, kinship.ErrNotFound)
		}
	}
}

// GEN-017, KIN-020, KIN-027
func TestGEN017DeletedPersonIsNotInTheTreeViewOrAmongTheRelatives(t *testing.T) {
	f := twoFamilies(t)
	f.add(t, "Leo", "", "male")
	f.link(t, "birth", "Ann", "Leo")
	f.link(t, "birth", "Antony", "Leo")
	antony := f.ids["Antony"]
	links, err := f.people.Links(t.Context(), f.user, f.tree, antony)
	if err != nil {
		t.Fatal(err)
	}
	var seen []shared.ID
	for _, link := range links.Parentages {
		seen = append(seen, link.ID)
	}
	for _, union := range links.Unions {
		seen = append(seen, union.ID)
	}
	if _, err := f.people.Delete(t.Context(), f.user, f.tree, antony, seen); err != nil {
		t.Fatal(err)
	}
	for name, id := range f.ids {
		view, err := f.kinship.TreeView(t.Context(), f.user, f.tree, id)
		relatives, relativesErr := f.kinship.Relatives(t.Context(), f.user, f.tree, id)
		if id == antony {
			if err != kinship.ErrNotFound || relativesErr != kinship.ErrNotFound {
				t.Errorf("view and relatives of Antony: %v and %v, want %v", err, relativesErr, kinship.ErrNotFound)
			}
			continue
		}
		if err != nil || relativesErr != nil {
			t.Fatalf("%s: %v, %v", name, err, relativesErr)
		}
		for _, person := range view.People {
			if person.ID == antony {
				t.Errorf("Antony is in the view of %s", name)
			}
		}
		for _, link := range view.Parentages {
			if link.Child == antony || link.Parent == antony {
				t.Errorf("a parentage of Antony is in the view of %s", name)
			}
		}
		for _, union := range view.Unions {
			if slices.Contains(union.Partners[:], antony) {
				t.Errorf("a union of Antony is in the view of %s", name)
			}
		}
		if slices.ContainsFunc(relatives.People, func(person kinship.Person) bool { return person.ID == antony }) {
			t.Errorf("Antony is among the relatives of %s", name)
		}
	}
}

// GEN-026, KIN-020: after a deletion and a restoration, every view is the same as before.
func TestGEN026RestoredPersonIsInTheTreeViewAgain(t *testing.T) {
	f := twoFamilies(t)
	antony := f.ids["Antony"]
	views := func() map[string]kinship.View {
		views := map[string]kinship.View{}
		for name, id := range f.ids {
			view, err := f.kinship.TreeView(t.Context(), f.user, f.tree, id)
			if err != nil {
				t.Fatal(err)
			}
			views[name] = view
		}
		return views
	}
	before := views()
	links, err := f.people.Links(t.Context(), f.user, f.tree, antony)
	if err != nil {
		t.Fatal(err)
	}
	var seen []shared.ID
	for _, link := range links.Parentages {
		seen = append(seen, link.ID)
	}
	for _, union := range links.Unions {
		seen = append(seen, union.ID)
	}
	if _, err := f.people.Delete(t.Context(), f.user, f.tree, antony, seen); err != nil {
		t.Fatal(err)
	}
	if _, err := f.people.Restore(t.Context(), f.user, f.tree, antony); err != nil {
		t.Fatal(err)
	}
	if after := views(); !reflect.DeepEqual(after, before) {
		t.Errorf("views = %+v, want %+v", after, before)
	}
}
