package postgres_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// unionOf returns the union of the two people, and fails the test if they have none.
func (f fixture) unionOf(t *testing.T, tree, one, other shared.ID) genealogy.Union {
	t.Helper()
	partners, err := genealogy.NewPartners(one, other)
	if err != nil {
		t.Fatal(err)
	}
	union, err := postgres.NewStore(f.database).UnionOf(t.Context(), tree, partners)
	if err != nil {
		t.Fatalf("union: %v", err)
	}
	return union
}

// secondParent is one of the two ways to get a parent of this kind.
type secondParent struct {
	name string
	add  func(ctx context.Context, tree, child, parent shared.ID, kind string) error
}

// waysToAParent are a new link, and a step link whose kind changes.
func (f fixture) waysToAParent(t *testing.T) []secondParent {
	return []secondParent{
		{"new link", func(ctx context.Context, tree, child, parent shared.ID, kind string) error {
			_, err := f.link(tree, child, parent, kind)(ctx)
			return err
		}},
		{"changed link", func(ctx context.Context, tree, child, parent shared.ID, kind string) error {
			_, err := f.changeKind(ctx, tree, f.linked(t, tree, child, parent, "step"), kind)
			return err
		}},
	}
}

// GEN-012
func TestGEN012SecondBirthParentMakesAUnionOfTheTwo(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, way := range f.waysToAParent(t) {
		for _, kind := range []string{"birth", "adoptive", "genetic", "foster", "guardian", "other"} {
			t.Run(way.name+" "+kind, func(t *testing.T) {
				ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
				f.linked(t, tree, ann, bob, "birth")
				f.hasUnions(t, tree, bob)
				if err := way.add(t.Context(), tree, ann, alice, kind); err != nil {
					t.Fatal(err)
				}
				if kind != "birth" {
					f.hasUnions(t, tree, bob)
					f.hasUnions(t, tree, alice)
					return
				}
				union := f.unionOf(t, tree, alice, bob)
				if union.Kind != nil {
					t.Errorf("kind = %+v, want none", union.Kind)
				}
				f.hasUnions(t, tree, bob, union)
				f.hasUnions(t, tree, alice, union)
				f.hasUnions(t, tree, ann)
			})
		}
	}
}

// GEN-012: Olena has an adoptive link, and then it becomes a birth link.
func TestGEN012AdoptiveLinkThatBecomesABirthLinkMakesAUnion(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob, olena := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	f.linked(t, tree, ann, bob, "birth")
	adoptive := f.linked(t, tree, ann, olena, "adoptive")
	f.hasUnions(t, tree, bob)
	if _, err := f.changeKind(t.Context(), tree, adoptive, "birth"); err != nil {
		t.Fatal(err)
	}
	f.hasUnions(t, tree, bob, f.unionOf(t, tree, olena, bob))
}

// GEN-012: a union comes only from two birth links, and a deleted link makes none.
func TestGEN012OtherLinksNextToABirthParentMakeNoUnion(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob, olena := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	f.linked(t, tree, ann, olena, "adoptive")
	// The other parent is only an adoptive one, and Bob has two links to Ann.
	f.linked(t, tree, ann, bob, "genetic")
	birth := f.linked(t, tree, ann, bob, "birth")
	if _, err := f.unlink(t.Context(), tree, birth); err != nil {
		t.Fatal(err)
	}
	f.hasUnions(t, tree, bob)
	f.hasUnions(t, tree, olena)
}

// GEN-012
func TestGEN012ExistingUnionOfTheBirthParentsKeepsItsKind(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, way := range f.waysToAParent(t) {
		t.Run(way.name, func(t *testing.T) {
			alice, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
			union := f.united(t, tree, alice, bob, "marriage")
			for range 2 {
				child := f.someone(t, tree, "")
				f.linked(t, tree, child, bob, "birth")
				if err := way.add(t.Context(), tree, child, alice, "birth"); err != nil {
					t.Fatal(err)
				}
				f.hasUnions(t, tree, alice, union)
			}
		})
	}
}

// GEN-012
func TestGEN012DeletedUnionIsNotCreatedAgainForTheSameTwoPeople(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, way := range f.waysToAParent(t) {
		t.Run(way.name, func(t *testing.T) {
			ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
			father := f.linked(t, tree, ann, bob, "birth")
			mother := f.linked(t, tree, ann, alice, "birth")
			if _, err := f.separate(t.Context(), tree, f.unionOf(t, tree, alice, bob)); err != nil {
				t.Fatal(err)
			}
			f.hasLinks(t, tree, ann, father, mother)

			// The same child gets the parent again, and another child gets both parents in the other order.
			if _, err := f.unlink(t.Context(), tree, mother); err != nil {
				t.Fatal(err)
			}
			if err := way.add(t.Context(), tree, ann, alice, "birth"); err != nil {
				t.Fatal(err)
			}
			olha := f.someone(t, tree, "female")
			f.linked(t, tree, olha, alice, "birth")
			if err := way.add(t.Context(), tree, olha, bob, "birth"); err != nil {
				t.Fatal(err)
			}
			f.hasUnions(t, tree, alice)
			f.hasUnions(t, tree, bob)
			f.remembers(t, tree, alice, bob, true)

			// The memory is about these two people only.
			olena, petro := f.someone(t, tree, "female"), f.someone(t, tree, "male")
			f.linked(t, tree, petro, bob, "birth")
			if err := way.add(t.Context(), tree, petro, olena, "birth"); err != nil {
				t.Fatal(err)
			}
			f.hasUnions(t, tree, bob, f.unionOf(t, tree, olena, bob))
		})
	}
}

// MAP-006, GEN-012
func TestMAP006UnionOfTheBirthParentsHasItsOwnRecord(t *testing.T) {
	f := open(t)
	for _, way := range f.waysToAParent(t) {
		t.Run(way.name, func(t *testing.T) {
			tree := f.tree(t)
			ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
			f.linked(t, tree, ann, bob, "birth")
			if err := way.add(t.Context(), tree, ann, alice, "birth"); err != nil {
				t.Fatal(err)
			}
			records := f.recordsOf(t, tree)
			link, got := records[len(records)-2], records[len(records)-1]
			if link.Command != "add_parentage" && link.Command != "change_parentage" {
				t.Errorf("record before the union = %+v, want the one of the link", link)
			}
			if want := (record{f.user, "add_union", f.unionOf(t, tree, alice, bob).ID, nil}); !reflect.DeepEqual(got, want) {
				t.Errorf("record = %+v, want %+v", got, want)
			}

			// A second child changes no union, so there is no record of one.
			olha := f.someone(t, tree, "female")
			f.linked(t, tree, olha, bob, "birth")
			if err := way.add(t.Context(), tree, olha, alice, "birth"); err != nil {
				t.Fatal(err)
			}
			unions := 0
			for _, record := range f.recordsOf(t, tree) {
				if record.Command == "add_union" {
					unions++
				}
			}
			if unions != 1 {
				t.Errorf("%d records of a union, want 1", unions)
			}
		})
	}
}

// MAP-006, GEN-012: the link, the union and both records are saved together, or none of them is.
func TestMAP006LinkIsNotSavedWithoutTheUnionAndItsRecord(t *testing.T) {
	for _, broken := range []struct{ name, sql string }{
		{"union", "ALTER TABLE nothlir.unions ADD CHECK (false)"},
		{"record of the union", "ALTER TABLE nothlir.changes ADD CHECK (command <> 'add_union')"},
	} {
		t.Run(broken.name, func(t *testing.T) {
			f := open(t)
			tree := f.tree(t)
			ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
			father := f.linked(t, tree, ann, bob, "birth")
			adoptive := f.linked(t, tree, ann, alice, "adoptive")
			f.execute(t, broken.sql)
			records := f.recordsOf(t, tree)
			if _, err := f.link(tree, ann, alice, "birth")(t.Context()); err == nil {
				t.Error("adding a link gave no error")
			}
			if _, err := f.changeKind(t.Context(), tree, adoptive, "birth"); err == nil {
				t.Error("changing a link gave no error")
			}
			f.hasLinks(t, tree, ann, father, adoptive)
			f.hasUnions(t, tree, bob)
			if got := f.recordsOf(t, tree); !reflect.DeepEqual(got, records) {
				t.Errorf("records = %+v, want %+v", got, records)
			}
		})
	}
}

// GEN-012: an import uses the store, and has only the unions that are in the file.
func TestGEN012StoreMakesNoUnionByItself(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	store := postgres.NewStore(f.database)
	ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	for _, parent := range []shared.ID{bob, alice} {
		if err := store.AddParentage(t.Context(), tree, genealogy.Parentage{
			ID: shared.NewID(), Status: genealogy.Open, Version: 1, Kind: genealogy.BirthParent, Child: ann, Parent: parent,
		}); err != nil {
			t.Fatal(err)
		}
	}
	f.hasUnions(t, tree, bob)
}
