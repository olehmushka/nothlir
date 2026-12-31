package invent_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/invent"
)

type tree struct {
	people  []invent.Person
	unions  []invent.Union
	parents map[int][]int
}

func collect(people int, seed uint64) tree {
	t := tree{parents: map[int][]int{}}
	for object := range invent.Tree(people, seed) {
		switch o := object.(type) {
		case invent.Person:
			t.people = append(t.people, o)
		case invent.Parentage:
			t.parents[o.Child] = append(t.parents[o.Child], o.Parent)
		case invent.Union:
			t.unions = append(t.unions, o)
		}
	}
	return t
}

func TestSameSeedGivesSameTree(t *testing.T) {
	first := slices.Collect(invent.Tree(1000, 1))
	if !reflect.DeepEqual(first, slices.Collect(invent.Tree(1000, 1))) {
		t.Error("the same size and seed gave two different trees")
	}
	if reflect.DeepEqual(first, slices.Collect(invent.Tree(1000, 2))) {
		t.Error("two seeds gave the same tree")
	}
}

func TestNumberOfPeople(t *testing.T) {
	for _, want := range []int{0, 1, 2, 3, 39, 41, 999, 10_007} {
		people := collect(want, 1).people
		if len(people) != want {
			t.Errorf("got %d people, want %d", len(people), want)
		}
		for i, person := range people {
			if person.ID != i+1 {
				t.Fatalf("person %d has the ID %d", i+1, person.ID)
			}
		}
	}
}

func TestStopEarly(t *testing.T) {
	// Go panics if the package gives another object after the loop has ended.
	for stop := range 200 {
		count := 0
		for range invent.Tree(100, 1) {
			if count == stop {
				break
			}
			count++
		}
	}
}

// ONT-022: every parent has a lower ID than the child, so no line of parents can come back to its start.
// ONT-021: nobody has a third birth parent.
func TestNobodyIsTheirOwnAncestor(t *testing.T) {
	for seed := range uint64(5) {
		tree := collect(10_000, seed)
		if len(tree.parents) == 0 {
			t.Fatal("nobody has a parent")
		}
		for child, parents := range tree.parents {
			if len(parents) > 2 || len(parents) == 2 && parents[0] == parents[1] {
				t.Errorf("person %d has the parents %v", child, parents)
			}
			for _, parent := range parents {
				if parent < 1 || parent >= child || child > len(tree.people) {
					t.Errorf("person %d has the parent %d", child, parent)
				}
			}
		}
	}
}

// ONT-020: each parent has a separate link, so a child can have only one known parent.
func TestSomeChildrenHaveOneKnownParent(t *testing.T) {
	for seed := range uint64(5) {
		children := map[int]int{}
		for _, parents := range collect(10_000, seed).parents {
			children[len(parents)]++
		}
		if children[1] == 0 || children[2] == 0 {
			t.Errorf("seed %d: %d children have one known parent and %d have two, want some of both", seed, children[1], children[2])
		}
	}
}

// ONT-023, and ONT-031: nobody is their own partner.
func TestTwoPeopleHaveOneUnion(t *testing.T) {
	for seed := range uint64(5) {
		tree := collect(10_000, seed)
		seen := map[[2]int]bool{}
		for _, union := range tree.unions {
			a, b := union.Partners[0], union.Partners[1]
			couple := [2]int{min(a, b), max(a, b)}
			if a == b || couple[0] < 1 || couple[1] > len(tree.people) {
				t.Errorf("a union has the partners %v", couple)
			}
			if seen[couple] {
				t.Errorf("%v have two unions", couple)
			}
			seen[couple] = true
		}
	}
}

// ONT-027: a family here is all the children of the same two parents.
func TestFamiliesAreJoinedTwice(t *testing.T) {
	for seed := range uint64(5) {
		tree := collect(10_000, seed)
		family := func(person int) (key [2]int, known bool) {
			parents := tree.parents[person]
			if len(parents) != 2 {
				return key, false
			}
			return [2]int{min(parents[0], parents[1]), max(parents[0], parents[1])}, true
		}
		// Different people must marry, or one person with two partners from one family would count too.
		first := map[[2][2]int][2]int{}
		unionsOf := map[int]int{}
		joinedTwice, severalUnions := 0, 0
		for _, union := range tree.unions {
			a, b := union.Partners[0], union.Partners[1]
			for _, partner := range union.Partners {
				unionsOf[partner]++
				if unionsOf[partner] == 2 {
					severalUnions++
				}
			}
			familyA, knownA := family(a)
			familyB, knownB := family(b)
			if !knownA || !knownB {
				continue
			}
			if slices.Compare(familyA[:], familyB[:]) > 0 {
				a, b, familyA, familyB = b, a, familyB, familyA
			}
			pair := [2][2]int{familyA, familyB}
			if before, found := first[pair]; !found {
				first[pair] = [2]int{a, b}
			} else if before[0] != a && before[1] != b {
				joinedTwice++
			}
		}
		if joinedTwice == 0 {
			t.Errorf("seed %d: no two families are joined by two unions", seed)
		}
		if severalUnions == 0 {
			t.Errorf("seed %d: nobody has more than one union", seed)
		}
	}
}
