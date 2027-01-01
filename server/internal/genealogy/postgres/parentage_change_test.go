package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func (f fixture) changeKind(ctx context.Context, tree shared.ID, seen genealogy.Parentage, kind string) (genealogy.Parentage, error) {
	return f.people.ChangeParentage(ctx, f.user, tree, seen.Child, seen.ID, seen.Version, kind)
}

func (f fixture) unlink(ctx context.Context, tree shared.ID, seen genealogy.Parentage) (genealogy.Parentage, error) {
	return f.people.DeleteParentage(ctx, f.user, tree, seen.Child, seen.ID, seen.Version)
}

func (f fixture) person(t *testing.T, tree, id shared.ID) genealogy.Person {
	t.Helper()
	person, err := f.people.Get(t.Context(), f.user, tree, id)
	if err != nil {
		t.Fatal(err)
	}
	return person
}

// hasLinks fails the test if the child has other links than these.
func (f fixture) hasLinks(t *testing.T, tree, child shared.ID, want ...genealogy.Parentage) {
	t.Helper()
	links := map[shared.ID]genealogy.Parentage{}
	for _, link := range want {
		links[link.ID] = link
	}
	if got := f.parentsOf(t, tree, child); !reflect.DeepEqual(got, links) {
		t.Errorf("links = %+v, want %+v", got, links)
	}
}

// ONT-020
func TestONT020KindIsChangedAndTheLinkIsDeletedWhileBothPeopleStay(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	people := []genealogy.Person{f.person(t, tree, ann), f.person(t, tree, bob)}
	other := f.linked(t, tree, ann, bob, "step")
	adoptive := f.linked(t, tree, ann, bob, "adoptive")

	foster, err := f.changeKind(t.Context(), tree, adoptive, "foster")
	want := adoptive
	want.Kind, want.Version = genealogy.FosterParent, 2
	if err != nil || foster != want {
		t.Fatalf("changed link = %+v, %v, want %+v", foster, err, want)
	}
	f.hasLinks(t, tree, ann, other, foster)

	if _, err := f.unlink(t.Context(), tree, foster); err != nil {
		t.Fatal(err)
	}
	f.hasLinks(t, tree, ann, other)
	for _, person := range people {
		f.isSaved(t, person)
	}
	if _, err := f.unlink(t.Context(), tree, foster); err != genealogy.ErrNotFound {
		t.Errorf("deleting again: %v, want %v", err, genealogy.ErrNotFound)
	}
}

// ONT-021, ONT-022
func TestONT021ONT022ChangeOfAKindKeepsTheRulesOfANewLink(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, tt := range []struct {
		name string
		// The sexes of the parents who have a link of this kind. The changed parent comes after them.
		kind  string
		sexes []string
		sex   string
		want  error
	}{
		{"third birth parent", "birth", []string{"female", "male"}, "", genealogy.ErrThirdBirthParent},
		{"third genetic parent", "genetic", []string{"female", "male"}, "", genealogy.ErrThirdGeneticParent},
		{"second birth mother", "birth", []string{"female"}, "female", genealogy.ErrSecondBirthMother},
		{"second birth father", "birth", []string{"male"}, "male", genealogy.ErrSecondBirthFather},
		{"second birth parent", "birth", []string{"female"}, "male", nil},
		{"unknown kind", "wrong", nil, "", genealogy.ErrParentageKindUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			child := f.someone(t, tree, "")
			for _, sex := range tt.sexes {
				f.linked(t, tree, child, f.someone(t, tree, sex), tt.kind)
			}
			f.changesTo(t, tree, f.linked(t, tree, child, f.someone(t, tree, tt.sex), "adoptive"), tt.kind, tt.want)
		})
	}
	t.Run("same kind as another link", func(t *testing.T) {
		ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
		f.linked(t, tree, ann, bob, "birth")
		f.changesTo(t, tree, f.linked(t, tree, ann, bob, "adoptive"), "birth", genealogy.ErrParentageExists)
	})
	t.Run("circle", func(t *testing.T) {
		ann, mother, bob := f.someone(t, tree, "female"), f.someone(t, tree, "female"), f.someone(t, tree, "male")
		f.linked(t, tree, ann, mother, "birth")
		f.linked(t, tree, mother, bob, "genetic")
		link := f.linked(t, tree, bob, ann, "adoptive")
		f.changesTo(t, tree, link, "birth", genealogy.ErrOwnAncestor)
		f.changesTo(t, tree, link, "genetic", genealogy.ErrOwnAncestor)
		f.changesTo(t, tree, link, "foster", nil)
	})
	t.Run("the link itself is not counted", func(t *testing.T) {
		child := f.someone(t, tree, "")
		f.linked(t, tree, child, f.someone(t, tree, "female"), "birth")
		f.linked(t, tree, child, f.someone(t, tree, "female"), "genetic")
		f.changesTo(t, tree, f.linked(t, tree, child, f.someone(t, tree, "male"), "birth"), "genetic", nil)
	})
}

// changesTo fails the test if the change of the kind has another result. A refused change must save nothing.
func (f fixture) changesTo(t *testing.T, tree shared.ID, link genealogy.Parentage, kind string, want error) {
	t.Helper()
	before := f.parentsOf(t, tree, link.Child)
	got, err := f.changeKind(t.Context(), tree, link, kind)
	if err != want {
		t.Errorf("change to %s = %+v, %v, want %v", kind, got, err, want)
	}
	if want == nil {
		before[link.ID] = got
	}
	if after := f.parentsOf(t, tree, link.Child); !reflect.DeepEqual(after, before) {
		t.Errorf("links = %+v, want %+v", after, before)
	}
}

// ONT-021
func TestONT021ChangeOfSexGivesNoSecondBirthMotherOrFather(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, tt := range []struct {
		name string
		// The other parent of the second child, and the kinds of both links.
		other, otherKind, kind string
		before, after          string
		want                   error
	}{
		{"second birth mother", "female", "birth", "birth", "male", "female", genealogy.ErrSecondBirthMother},
		{"second birth father", "male", "birth", "birth", "female", "male", genealogy.ErrSecondBirthFather},
		{"sex was unknown", "female", "birth", "birth", "", "female", genealogy.ErrSecondBirthMother},
		{"sex becomes other", "female", "birth", "birth", "male", "other", nil},
		{"sex becomes unknown", "female", "birth", "birth", "male", "", nil},
		{"two of other sex", "other", "birth", "birth", "male", "other", nil},
		{"sex of the other parent is unknown", "", "birth", "birth", "male", "female", nil},
		{"adoptive mother and birth mother", "female", "birth", "adoptive", "male", "female", nil},
		{"birth mother and adoptive mother", "female", "adoptive", "birth", "male", "female", nil},
		{"two genetic mothers", "female", "genetic", "genetic", "male", "female", nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			parent := f.someone(t, tree, tt.before)
			// The first child has no other parent, so every child must be checked.
			f.linked(t, tree, f.someone(t, tree, ""), parent, "birth")
			child := f.someone(t, tree, "")
			f.linked(t, tree, child, f.someone(t, tree, tt.other), tt.otherKind)
			f.linked(t, tree, child, parent, tt.kind)

			person := f.person(t, tree, parent)
			records := len(f.recordsOf(t, tree))
			got, err := f.people.ChangeSex(t.Context(), f.user, tree, parent, seenOf(person), sexOf(tt.after))
			if err != tt.want {
				t.Fatalf("change = %+v, %v, want %v", got, err, tt.want)
			}
			if tt.want == nil {
				person, records = got, records+1
			}
			f.isSaved(t, person)
			if got := len(f.recordsOf(t, tree)); got != records {
				t.Errorf("%d records, want %d", got, records)
			}
		})
	}
}

func seenOf(person genealogy.Person) *genealogy.SeenSex {
	if person.Sex == nil {
		return nil
	}
	return seen(person.Sex)
}

func sexOf(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

// ONT-021: each of the two changes is right alone.
func TestONT021ChangeOfSexAndANewLinkWaitForEachOther(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	female := "female"
	for _, linkFirst := range []bool{true, false} {
		child, olena := f.someone(t, tree, ""), f.someone(t, tree, "")
		f.linked(t, tree, child, f.someone(t, tree, "female"), "birth")
		first := func(ctx context.Context) error {
			_, err := f.link(tree, child, olena, "birth")(ctx)
			return err
		}
		second := func(ctx context.Context) error {
			_, err := f.people.ChangeSex(ctx, f.user, tree, olena, nil, &female)
			return err
		}
		if !linkFirst {
			first, second = second, first
		}
		ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
		defer cancel()
		result := make(chan error, 1)
		err := f.database.InTransaction(ctx, func(inside context.Context) error {
			if err := first(inside); err != nil {
				return err
			}
			go func() { result <- second(ctx) }()
			f.waitForALock(t)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := <-result; !errors.Is(err, genealogy.ErrSecondBirthMother) {
			t.Errorf("link first %v: the second change gave %v, want %v", linkFirst, err, genealogy.ErrSecondBirthMother)
		}
	}
}

// MAP-009
func TestMAP009OldVersionOfAParentageIsRefused(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
	old := f.linked(t, tree, ann, bob, "adoptive")
	current, err := f.changeKind(t.Context(), tree, old, "foster")
	if err != nil {
		t.Fatal(err)
	}
	// The kind is the current one, or is wrong, but the user must first see the newer value.
	for _, kind := range []string{"step", "foster", "wrong"} {
		if got, err := f.changeKind(t.Context(), tree, old, kind); err != genealogy.ErrChanged || got != current {
			t.Errorf("change to %s = %+v, %v, want %+v and %v", kind, got, err, current, genealogy.ErrChanged)
		}
	}
	if got, err := f.unlink(t.Context(), tree, old); err != genealogy.ErrChanged || got != current {
		t.Errorf("delete = %+v, %v, want %+v and %v", got, err, current, genealogy.ErrChanged)
	}
	f.hasLinks(t, tree, ann, current)
}

// MAP-006
func TestMAP006ChangedAndDeletedLinksHaveOneRecordWithTheValueBefore(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
	adoptive := f.linked(t, tree, ann, bob, "adoptive")
	foster, err := f.changeKind(t.Context(), tree, adoptive, "foster")
	if err != nil {
		t.Fatal(err)
	}
	// The same kind again is not a change, and a refused change has no record.
	if got, err := f.changeKind(t.Context(), tree, foster, "foster"); err != nil || got != foster {
		t.Errorf("the same kind = %+v, %v, want %+v", got, err, foster)
	}
	if _, err := f.changeKind(t.Context(), tree, foster, "wrong"); err != genealogy.ErrParentageKindUnknown {
		t.Errorf("wrong kind: %v, want %v", err, genealogy.ErrParentageKindUnknown)
	}
	if _, err := f.unlink(t.Context(), tree, foster); err != nil {
		t.Fatal(err)
	}
	before := func(kind string, version float64) map[string]any {
		return map[string]any{"child": ann.String(), "parent": bob.String(), "status": "open", "version": version, "kind": kind}
	}
	want := []record{
		{f.user, "add_person", ann, nil},
		{f.user, "add_person", bob, nil},
		{f.user, "add_parentage", adoptive.ID, nil},
		{f.user, "change_parentage", adoptive.ID, before("adoptive", 1)},
		{f.user, "delete_parentage", adoptive.ID, before("foster", 2)},
	}
	if got := f.recordsOf(t, tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// MAP-006
func TestMAP006NoLinkIsChangedOrDeletedWithoutTheRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann := f.someone(t, tree, "")
	link := f.linked(t, tree, ann, f.someone(t, tree, ""), "adoptive")
	f.execute(t, "ALTER TABLE nothlir.changes RENAME TO broken")
	if _, err := f.changeKind(t.Context(), tree, link, "foster"); err == nil {
		t.Error("changing a link gave no error")
	}
	if _, err := f.unlink(t.Context(), tree, link); err == nil {
		t.Error("deleting a link gave no error")
	}
	f.hasLinks(t, tree, ann, link)
}

// MAP-003
func TestMAP003OnlyAMemberChangesAParentageOfThisChild(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, bob := f.someone(t, own, ""), f.someone(t, own, "")
	link := f.linked(t, own, ann, bob, "adoptive")
	for _, tt := range []struct {
		name                  string
		user, tree, child, id shared.ID
	}{
		{"stranger", shared.NewID(), own, ann, link.ID},
		{"another tree", f.user, another, ann, link.ID},
		{"the parent in place of the child", f.user, own, bob, link.ID},
		{"unknown child", f.user, own, shared.NewID(), link.ID},
		{"unknown link", f.user, own, ann, shared.NewID()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.people.ChangeParentage(t.Context(), tt.user, tt.tree, tt.child, tt.id, 1, "foster"); err != genealogy.ErrNotFound {
				t.Errorf("change: %v, want %v", err, genealogy.ErrNotFound)
			}
			if _, err := f.people.DeleteParentage(t.Context(), tt.user, tt.tree, tt.child, tt.id, 1); err != genealogy.ErrNotFound {
				t.Errorf("delete: %v, want %v", err, genealogy.ErrNotFound)
			}
		})
	}
	f.hasLinks(t, own, ann, link)
}
