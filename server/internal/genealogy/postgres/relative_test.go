package postgres_test

import (
	"context"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func (f fixture) relate(ctx context.Context, tree, person shared.ID, values genealogy.NewRelativeValues) (genealogy.AddedRelative, error) {
	return f.people.AddRelative(ctx, f.user, tree, person, values)
}

// related fails the test if the relative is refused.
func (f fixture) related(t *testing.T, tree, person shared.ID, values genealogy.NewRelativeValues) shared.ID {
	t.Helper()
	added, err := f.relate(t.Context(), tree, person, values)
	if err != nil {
		t.Fatalf("%s: %v", values.Relation, err)
	}
	return added.Person.ID
}

// kinds returns the kinds of the links from the child to each of their parents.
func (f fixture) kinds(t *testing.T, tree, child shared.ID) map[shared.ID][]string {
	t.Helper()
	kinds := map[shared.ID][]string{}
	for _, link := range f.parentsOf(t, tree, child) {
		kinds[link.Parent] = append(kinds[link.Parent], string(link.Kind))
		slices.Sort(kinds[link.Parent])
	}
	return kinds
}

func (f fixture) hasKinds(t *testing.T, tree, child shared.ID, want map[shared.ID][]string) {
	t.Helper()
	if got := f.kinds(t, tree, child); !reflect.DeepEqual(got, want) {
		t.Errorf("parents = %v, want %v", got, want)
	}
}

// refusedRelative fails the test if anything at all is saved, or if the reason is another one.
func (f fixture) refusedRelative(t *testing.T, tree, person shared.ID, values genealogy.NewRelativeValues, want error) {
	t.Helper()
	counts := func() (all [5]int) {
		for i, table := range []string{"people", "parentages", "unions", "changes", "people_list_entries"} {
			all[i] = f.count(t, table)
		}
		return all
	}
	before := counts()
	// The errors are compared with ==, because a wrapped one could say more (MAP-003).
	if _, err := f.relate(t.Context(), tree, person, values); err != want {
		t.Errorf("%s: error = %v, want %v", values.Relation, err, want)
	}
	if after := counts(); after != before {
		t.Errorf("people, parentages, unions, changes and list = %v after a refused relative, want %v", after, before)
	}
}

// withNew and withExisting are the two ways to say who the relative is.
func withNew(values genealogy.NewRelativeValues, sex string) genealogy.NewRelativeValues {
	values.New = &genealogy.NewPersonValues{Sex: sexOf(sex)}
	return values
}

func withExisting(values genealogy.NewRelativeValues, person shared.ID) genealogy.NewRelativeValues {
	values.Existing = &person
	return values
}

// GEN-010
func TestGEN010EachRelativeIsAddedInOneStep(t *testing.T) {
	for _, existing := range []bool{false, true} {
		name := "new"
		if existing {
			name = "existing"
		}
		t.Run(name, func(t *testing.T) {
			f := open(t)
			tree := f.tree(t)
			add := func(person shared.ID, values genealogy.NewRelativeValues, sex string) shared.ID {
				t.Helper()
				if !existing {
					return f.related(t, tree, person, withNew(values, sex))
				}
				relative := f.someone(t, tree, sex)
				if got := f.related(t, tree, person, withExisting(values, relative)); got != relative {
					t.Errorf("relative = %v, want %v", got, relative)
				}
				return relative
			}
			ann := f.someone(t, tree, "female")
			alice := add(ann, genealogy.NewRelativeValues{Relation: "parent", Kind: "birth"}, "female")
			f.hasKinds(t, tree, ann, map[shared.ID][]string{alice: {"birth"}})
			maya := add(ann, genealogy.NewRelativeValues{Relation: "child", Kind: "adoptive"}, "female")
			f.hasKinds(t, tree, maya, map[shared.ID][]string{ann: {"adoptive"}})
			david := add(ann, genealogy.NewRelativeValues{Relation: "partner"}, "male")
			f.hasUnions(t, tree, ann, f.unionOf(t, tree, ann, david))
			for _, sex := range []string{"male", "female"} {
				sibling := add(ann, genealogy.NewRelativeValues{Relation: "sibling", SharedParents: []shared.ID{alice}}, sex)
				f.hasKinds(t, tree, sibling, map[shared.ID][]string{alice: {"birth"}})
				if got := f.person(t, tree, sibling).Sex; got == nil || string(got.Value) != sex {
					t.Errorf("sex = %+v, want %s", got, sex)
				}
			}
			if got := f.count(t, "people"); got != 6 {
				t.Errorf("%d people, want 6", got)
			}
		})
	}
}

// GEN-010: the new person, the links and the records are saved together, or none of them are.
func TestGEN010RefusedLinkSavesNothing(t *testing.T) {
	f := open(t)
	tree, otherTree := f.tree(t), f.tree(t)
	alice, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	ann, chen := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	f.linked(t, tree, ann, alice, "birth")
	f.linked(t, tree, ann, bob, "birth")
	f.linked(t, tree, chen, alice, "birth")
	olha, hidden := f.someone(t, tree, "female"), f.someone(t, otherTree, "male")
	lonely := f.someone(t, tree, "male")
	// The list is made, so a place in it would be seen.
	f.parts(t, tree)
	missing, wrong := shared.NewID(), "wrong"
	parent := genealogy.NewRelativeValues{Relation: "parent", Kind: "birth"}
	child := genealogy.NewRelativeValues{Relation: "child", Kind: "birth"}
	childWith := func(other shared.ID) genealogy.NewRelativeValues {
		return genealogy.NewRelativeValues{Relation: "child", Kind: "birth", OtherParent: &other}
	}
	sibling := func(parents ...shared.ID) genealogy.NewRelativeValues {
		return genealogy.NewRelativeValues{Relation: "sibling", SharedParents: parents}
	}
	partner := genealogy.NewRelativeValues{Relation: "partner"}
	for _, tt := range []struct {
		name   string
		person shared.ID
		values genealogy.NewRelativeValues
		want   error
	}{
		{"third birth parent", ann, withNew(parent, ""), genealogy.ErrThirdBirthParent},
		{"second birth mother", chen, withNew(parent, "female"), genealogy.ErrSecondBirthMother},
		{"own ancestor", ann, withExisting(child, alice), genealogy.ErrOwnAncestor},
		{"second link of a child", alice, withNew(childWith(olha), ""), genealogy.ErrSecondBirthMother},
		{"the same other parent", alice, withNew(childWith(alice), ""), genealogy.ErrParentageExists},
		{"missing other parent", alice, withNew(childWith(missing), ""), genealogy.ErrNotFound},
		{"other parent of another tree", alice, withNew(childWith(hidden), ""), genealogy.ErrNotFound},
		{"second link of a brother", ann, withExisting(sibling(bob, alice), chen), genealogy.ErrParentageExists},
		{"missing person", missing, withNew(partner, ""), genealogy.ErrNotFound},
		{"missing relative", ann, withExisting(partner, missing), genealogy.ErrNotFound},
		{"relative of another tree", ann, withExisting(partner, hidden), genealogy.ErrNotFound},
		{"missing shared parent", ann, withNew(sibling(bob, missing), ""), genealogy.ErrNotFound},
		{"shared parent who is no parent", ann, withNew(sibling(bob, olha), ""), genealogy.ErrNotAParent},
		{"no shared parent of known ones", ann, withNew(sibling(), ""), genealogy.ErrNoSharedParent},
		{"no shared parent, but the brother has one", lonely, withExisting(sibling(), chen), genealogy.ErrNoSharedParent},
		{"own sibling", lonely, withExisting(sibling(), lonely), genealogy.ErrParentageExists},
		{"own parent", ann, withExisting(genealogy.NewRelativeValues{Relation: "parent", Kind: "step"}, ann), genealogy.ErrOwnParent},
		{"own partner", ann, withExisting(partner, ann), genealogy.ErrOwnPartner},
		{"existing couple", alice, withExisting(partner, bob), genealogy.ErrUnionExists},
		{"wrong sex", ann, withNew(partner, wrong), genealogy.ErrSexMalformed},
		{"wrong kind", ann, withNew(genealogy.NewRelativeValues{Relation: "parent", Kind: wrong}, ""), genealogy.ErrParentageKindUnknown},
		{"no kind", ann, withNew(genealogy.NewRelativeValues{Relation: "child"}, ""), genealogy.ErrParentageKindUnknown},
		{"wrong relation", ann, withNew(genealogy.NewRelativeValues{Relation: wrong}, ""), genealogy.ErrRelativeMalformed},
		{"nobody", ann, partner, genealogy.ErrRelativeMalformed},
		{"new and existing", ann, withExisting(withNew(partner, ""), olha), genealogy.ErrRelativeMalformed},
		{"partner with a kind", ann, withNew(genealogy.NewRelativeValues{Relation: "partner", Kind: "birth"}, ""), genealogy.ErrRelativeMalformed},
		{"sibling with a kind", ann, withNew(genealogy.NewRelativeValues{Relation: "sibling", Kind: "birth"}, ""), genealogy.ErrRelativeMalformed},
		{"parent with another parent", ann, withNew(genealogy.NewRelativeValues{Relation: "parent", Kind: "step", OtherParent: &bob}, ""), genealogy.ErrRelativeMalformed},
		{"child with shared parents", ann, withNew(genealogy.NewRelativeValues{Relation: "child", Kind: "step", SharedParents: []shared.ID{bob}}, ""), genealogy.ErrRelativeMalformed},
	} {
		t.Run(tt.name, func(t *testing.T) { f.refusedRelative(t, tree, tt.person, tt.values, tt.want) })
	}
}

// GEN-010, ONT-023: the refused partner comes with the union that exists.
func TestONT023ExistingUnionIsGivenForAPartner(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	union := f.united(t, tree, ann, antony, "marriage")
	got, err := f.relate(t.Context(), tree, antony, withExisting(genealogy.NewRelativeValues{Relation: "partner"}, ann))
	if err != genealogy.ErrUnionExists || !reflect.DeepEqual(got.Union, union) {
		t.Errorf("relative = %+v, %v, want %+v and %v", got, err, union, genealogy.ErrUnionExists)
	}
}

// GEN-010, MAP-006: every new thing has a record with the command that makes it, in the order of the steps.
func TestMAP006RelativeHasTheRecordsOfEachStep(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann := f.someone(t, tree, "female")
	chen := f.related(t, tree, ann, withNew(genealogy.NewRelativeValues{Relation: "sibling"}, "male"))
	var parent shared.ID
	for id := range f.kinds(t, tree, chen) {
		parent = id
	}
	linkOf := func(child shared.ID) shared.ID {
		for id := range f.parentsOf(t, tree, child) {
			return id
		}
		return shared.ID{}
	}
	want := []record{
		{f.user, "add_person", ann, nil},
		{f.user, "add_person", chen, nil},
		{f.user, "add_person", parent, nil},
		{f.user, "add_parentage", linkOf(ann), nil},
		{f.user, "add_parentage", linkOf(chen), nil},
	}
	if got := f.recordsOf(t, tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// GEN-010, MAP-006: an error of the last step also takes back the first ones.
func TestGEN010RelativeIsNotSavedWithoutTheLastRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	f.execute(t, "ALTER TABLE nothlir.changes ADD CHECK (command <> 'add_union')")
	values := withNew(genealogy.NewRelativeValues{Relation: "child", Kind: "birth", OtherParent: &bob}, "")
	if _, err := f.relate(t.Context(), tree, ann, values); err == nil {
		t.Error("the relative gave no error")
	}
	if people, links, records := f.count(t, "people"), f.count(t, "parentages"), len(f.recordsOf(t, tree)); people != 2 || links != 0 || records != 2 {
		t.Errorf("%d people, %d links, %d records, want 2, 0 and 2", people, links, records)
	}
}

// GEN-011
func TestGEN011SiblingGetsTheSameKindOfLinkToTheChosenParents(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, alice, bob, olena := f.someone(t, tree, "female"), f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	f.linked(t, tree, ann, alice, "birth")
	f.linked(t, tree, ann, bob, "birth")
	f.linked(t, tree, ann, bob, "genetic")
	f.linked(t, tree, ann, olena, "adoptive")
	sibling := func(parents ...shared.ID) shared.ID {
		return f.related(t, tree, ann, withNew(genealogy.NewRelativeValues{Relation: "sibling", SharedParents: parents}, "male"))
	}
	f.hasKinds(t, tree, sibling(alice), map[shared.ID][]string{alice: {"birth"}})
	f.hasKinds(t, tree, sibling(olena), map[shared.ID][]string{olena: {"adoptive"}})
	f.hasKinds(t, tree, sibling(alice, bob, olena),
		map[shared.ID][]string{alice: {"birth"}, bob: {"birth", "genetic"}, olena: {"adoptive"}})
	if got := f.count(t, "unions"); got != 1 {
		t.Errorf("%d unions, want only the one of Alice and Bob", got)
	}
}

// GEN-011
func TestGEN011UnknownParentIsCreatedForBothSiblings(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	// The list is made before, so the new parent must be put in it.
	f.parts(t, tree)
	ann := f.someone(t, tree, "female")
	chen := f.related(t, tree, ann, withNew(genealogy.NewRelativeValues{Relation: "sibling"}, "male"))
	parents := f.kinds(t, tree, ann)
	f.hasKinds(t, tree, chen, parents)
	if len(parents) != 1 {
		t.Fatalf("parents = %v, want one", parents)
	}
	for id, kinds := range parents {
		if parent := f.person(t, tree, id); len(parent.Names) != 0 || parent.Sex != nil || !slices.Equal(kinds, []string{"birth"}) {
			t.Errorf("parent = %+v with the links %v, want nobody known and a birth link", parent, kinds)
		}
		listed := slices.ContainsFunc(f.parts(t, tree), func(person genealogy.ListedPerson) bool { return person.ID == id })
		if !listed {
			t.Error("the new parent is not in the list of people")
		}
	}
}

// GEN-012
func TestGEN012ChildOfTwoBirthParentsMakesThemACouple(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, kind := range []string{"birth", "adoptive"} {
		ann, david := f.someone(t, tree, "female"), f.someone(t, tree, "male")
		maya := f.related(t, tree, ann, withNew(genealogy.NewRelativeValues{Relation: "child", Kind: kind, OtherParent: &david}, "female"))
		f.hasKinds(t, tree, maya, map[shared.ID][]string{ann: {kind}, david: {kind}})
		if kind == "birth" {
			f.hasUnions(t, tree, ann, f.unionOf(t, tree, ann, david))
		} else {
			f.hasUnions(t, tree, ann)
		}
	}
}

// GEN-018
func TestGEN018DaughterIsSavedAsFemaleAndAsAChild(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, female := f.someone(t, tree, "female"), "female"
	added, err := f.relate(t.Context(), tree, ann, genealogy.NewRelativeValues{
		Relation: "child", Kind: "birth",
		New: &genealogy.NewPersonValues{Names: []genealogy.NewNameValues{nameValues("birth", "Maya")}, Sex: &female},
	})
	if err != nil {
		t.Fatal(err)
	}
	f.isSaved(t, added.Person)
	maya := added.Person
	if maya.Sex == nil || maya.Sex.Value != genealogy.Female || len(maya.Names) != 1 || maya.Names[0].Forms[0].FullName != "Maya" {
		t.Errorf("person = %+v, want the female Maya", maya)
	}
	f.hasKinds(t, tree, maya.ID, map[shared.ID][]string{ann: {"birth"}})
}

// ONT-027
func TestONT027FamilyIsEnteredOnlyWithRelatives(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	partnerOf := func(person shared.ID, sex string) shared.ID {
		t.Helper()
		return f.related(t, tree, person, withNew(genealogy.NewRelativeValues{Relation: "partner"}, sex))
	}
	childOf := func(person, other shared.ID, sex string) shared.ID {
		t.Helper()
		return f.related(t, tree, person, withNew(genealogy.NewRelativeValues{Relation: "child", Kind: "birth", OtherParent: &other}, sex))
	}
	alice := f.someone(t, tree, "female")
	bob := partnerOf(alice, "male")
	chen := childOf(alice, bob, "male")
	ann := f.related(t, tree, chen, withNew(genealogy.NewRelativeValues{Relation: "sibling", SharedParents: []shared.ID{alice, bob}}, "female"))
	nicole := partnerOf(chen, "female")
	elizabeth := f.related(t, tree, nicole, withNew(genealogy.NewRelativeValues{Relation: "parent", Kind: "birth"}, "female"))
	kevin := f.related(t, tree, nicole, withNew(genealogy.NewRelativeValues{Relation: "parent", Kind: "birth"}, "male"))
	antony := childOf(kevin, elizabeth, "male")
	f.related(t, tree, ann, withExisting(genealogy.NewRelativeValues{Relation: "partner"}, antony))
	david := partnerOf(ann, "male")
	if people, unions, links := f.count(t, "people"), f.count(t, "unions"), f.count(t, "parentages"); people != 9 || unions != 5 || links != 8 {
		t.Errorf("%d people, %d unions and %d parentages, want 9, 5 and 8", people, unions, links)
	}
	f.hasUnions(t, tree, ann, f.unionOf(t, tree, ann, antony), f.unionOf(t, tree, ann, david))
}

// GEN-010: a name of the person changes at the same moment. In a wrong order of locks, both would wait for ever.
func TestGEN010RelativeWaitsForAChangeOfThePerson(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.parts(t, tree)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	// Each of the two people is the one who is being changed.
	for _, changed := range []shared.ID{ann, bob} {
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		done := make(chan error, 1)
		err := f.database.InTransaction(ctx, func(inside context.Context) error {
			if _, err := postgres.NewStore(f.database).PersonForChange(inside, tree, changed); err != nil {
				return err
			}
			go func() {
				_, err := f.relate(ctx, tree, ann, withNew(genealogy.NewRelativeValues{Relation: "child", Kind: "birth", OtherParent: &bob}, ""))
				done <- err
			}()
			f.waitForALock(t)
			_, err := f.people.AddName(inside, f.user, tree, changed, nameValues("birth", "Olena Koval"))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Error(err)
		}
		cancel()
	}
	if got := f.count(t, "parentages"); got != 4 {
		t.Errorf("%d parentages, want 4", got)
	}
}
