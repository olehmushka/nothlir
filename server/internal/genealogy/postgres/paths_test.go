package postgres_test

import (
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func (f fixture) hasPaths(t *testing.T, tree, person shared.ID, want genealogy.Paths) {
	t.Helper()
	if got, err := f.people.Paths(t.Context(), f.user, tree, person); err != nil || got != want {
		t.Errorf("paths = %q, %v, want %q", got, err, want)
	}
}

// seenClaims are what the user says to have seen.
func seenClaims(person genealogy.Person) genealogy.SeenClaims {
	claims := genealogy.SeenClaims{Names: map[shared.ID]int64{}}
	if person.Sex != nil {
		claims.Sex = seen(person.Sex)
	}
	for _, name := range person.Names {
		claims.Names[name.ID] = name.Version
	}
	return claims
}

// GEN-025
func TestGEN025PersonBetweenTwoOthersCanStayWithoutAName(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	bob, maya, chen := f.someone(t, tree, "male"), f.someone(t, tree, "female"), f.add(t, tree, olena())
	up := f.linked(t, tree, chen.ID, bob, "birth")
	down := f.linked(t, tree, maya, chen.ID, "birth")
	f.hasPaths(t, tree, chen.ID, genealogy.PathsLost)
	if _, err := f.people.RemoveNamesAndSex(t.Context(), f.user, tree, chen.ID, seenClaims(chen)); err != nil {
		t.Fatal(err)
	}
	// Bob is still the grandfather of Maya.
	f.hasLinks(t, tree, maya, down)
	f.hasLinks(t, tree, chen.ID, up)
	if got := idsAround(f.around(t, tree, maya, 2)); !slices.Equal(got, []shared.ID{maya, chen.ID, bob}) {
		t.Errorf("people around Maya = %v, want Chen and then Bob", got)
	}
}

// GEN-025, ONT-027
func TestGEN025NobodyLosesAPathInTheTwoFamilies(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	family := f.twoFamilies(t, tree)
	daughter := f.someone(t, tree, "female")
	f.linked(t, tree, daughter, family["Chen"], "birth")
	f.linked(t, tree, daughter, family["Nicole"], "birth")
	// A child without children.
	f.hasPaths(t, tree, daughter, genealogy.PathsKept)
	// Her parents are still reached through Antony and Ann.
	f.hasPaths(t, tree, family["Nicole"], genealogy.PathsKept)
	// David has only his union with Ann.
	f.hasPaths(t, tree, family["Ann"], genealogy.PathsLost)
	// A deleted person is not a way for anybody.
	f.deleted(t, tree, family["Antony"])
	f.hasPaths(t, tree, family["Nicole"], genealogy.PathsLost)
}

// GEN-025, MAP-007
func TestMAP007PathsInALargeTreeAreNotKnownInUnderOneSecond(t *testing.T) {
	for name, parent := range map[string]string{"wide": "number / 2", "narrow": "number - 1"} {
		t.Run(name, func(t *testing.T) {
			f := open(t)
			tree := f.tree(t)
			chen := f.someone(t, tree, "")
			// Each of the two parts has one person at the top, who is a parent of Chen.
			for range 2 {
				top := f.someone(t, tree, "")
				f.linked(t, tree, chen, top, "adoptive")
				f.execute(t, `WITH numbers AS (
						SELECT number, CASE number WHEN 1 THEN $2::uuid ELSE gen_random_uuid() END AS id FROM generate_series(1, 15000) AS number
					), added AS MATERIALIZED (SELECT * FROM numbers), people AS (
						INSERT INTO nothlir.people (tree, id, version) SELECT $1, id, 1 FROM added WHERE number > 1
					)
					INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
					SELECT $1, gen_random_uuid(), children.id, parents.id, 'open', 1, 'birth'
					FROM added AS children JOIN added AS parents ON parents.number = children.`+parent+` WHERE children.number > 1`, tree, top)
			}
			f.execute(t, "ANALYZE")
			start := time.Now()
			f.hasPaths(t, tree, chen, genealogy.PathsNotKnown)
			took := time.Since(start)
			t.Logf("the answer took %v", took)
			if took >= time.Second {
				t.Errorf("the answer took %v, want under one second", took)
			}
		})
	}
}

// GEN-040
func TestGEN040PersonStaysWithoutANameAndWithoutASex(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, olena())
	person = f.choose(t, person, person.Names[0].ID)
	f.shows(t, tree, "Олена Бондар")
	got, err := f.people.RemoveNamesAndSex(t.Context(), f.user, tree, person.ID, seenClaims(person))
	// The version grows, because the chosen name is gone.
	want := genealogy.Person{ID: person.ID, Tree: tree, Version: person.Version + 1}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("person = %+v, %v, want %+v", got, err, want)
	}
	f.isSaved(t, want)
	f.shows(t, tree, "-")
	f.finds(t, tree, "олена")
	// Nothing is left to remove.
	records := len(f.recordsOf(t, tree))
	if _, err := f.people.RemoveNamesAndSex(t.Context(), f.user, tree, person.ID, seenClaims(want)); err != nil {
		t.Error(err)
	}
	if got := len(f.recordsOf(t, tree)); got != records {
		t.Errorf("%d records, want %d", got, records)
	}
}

// MAP-006: the records are the same as when the user removes the values one by one.
func TestMAP006EachRemovedValueHasItsRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	one, other := f.add(t, tree, olena()), f.add(t, tree, olena())
	one, other = f.choose(t, one, one.Names[1].ID), f.choose(t, other, other.Names[1].ID)
	before := len(f.recordsOf(t, tree))
	if _, err := f.people.RemoveNamesAndSex(t.Context(), f.user, tree, one.ID, seenClaims(one)); err != nil {
		t.Fatal(err)
	}
	together := f.recordsOf(t, tree)[before:]
	for _, name := range other.Names {
		if _, err := f.people.DeleteName(t.Context(), f.user, tree, other.ID, name.ID, name.Version); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := f.people.ChangeSex(t.Context(), f.user, tree, other.ID, seen(other.Sex), nil); err != nil {
		t.Fatal(err)
	}
	alone := f.recordsOf(t, tree)[before+len(together):]
	// The two people have the same values, and only their IDs are different.
	for i, claim := range []shared.ID{one.Names[0].ID, one.Names[1].ID, one.Sex.ID} {
		if len(together) != 3 || len(alone) != 3 {
			t.Fatalf("%d and %d records, want 3 each", len(together), len(alone))
		}
		if together[i].Subject != claim || together[i].Before["person"] != one.ID.String() {
			t.Errorf("record %d = %+v, want one about %s", i, together[i], claim)
		}
		alone[i].Subject, alone[i].Before["person"] = claim, one.ID.String()
	}
	if !reflect.DeepEqual(together, alone) {
		t.Errorf("records = %+v, want %+v", together, alone)
	}
}

// MAP-009
func TestMAP009OtherNamesOrAnotherSexThanTheUserSawStay(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, olena())
	records := len(f.recordsOf(t, tree))
	for name, change := range map[string]func(*genealogy.SeenClaims){
		"a name that the user did not see": func(c *genealogy.SeenClaims) { delete(c.Names, person.Names[0].ID) },
		"old version of a name":            func(c *genealogy.SeenClaims) { c.Names[person.Names[0].ID] = 2 },
		"a name that is gone":              func(c *genealogy.SeenClaims) { c.Names[shared.NewID()] = 1 },
		"a sex that the user did not see":  func(c *genealogy.SeenClaims) { c.Sex = nil },
		"old version of the sex":           func(c *genealogy.SeenClaims) { c.Sex.Version = 2 },
	} {
		claims := seenClaims(person)
		change(&claims)
		got, err := f.people.RemoveNamesAndSex(t.Context(), f.user, tree, person.ID, claims)
		if err != genealogy.ErrChanged || !reflect.DeepEqual(got, person) {
			t.Errorf("%s: %+v, %v, want the current person and %v", name, got, err, genealogy.ErrChanged)
		}
	}
	f.isSaved(t, person)
	if got := len(f.recordsOf(t, tree)); got != records {
		t.Errorf("%d records, want %d", got, records)
	}
}

// MAP-003
func TestMAP003OnlyAMemberAsksForPathsOrRemovesNames(t *testing.T) {
	f := open(t)
	tree, other := f.tree(t), f.tree(t)
	person, deleted := f.add(t, tree, olena()), f.someone(t, tree, "")
	f.deleted(t, tree, deleted)
	for name, ask := range map[string][3]shared.ID{
		"stranger":       {shared.NewID(), tree, person.ID},
		"missing tree":   {f.user, shared.NewID(), person.ID},
		"another tree":   {f.user, other, person.ID},
		"missing person": {f.user, tree, shared.NewID()},
		"deleted person": {f.user, tree, deleted},
	} {
		if _, err := f.people.Paths(t.Context(), ask[0], ask[1], ask[2]); err != genealogy.ErrNotFound {
			t.Errorf("%s: paths = %v, want %v", name, err, genealogy.ErrNotFound)
		}
		if _, err := f.people.RemoveNamesAndSex(t.Context(), ask[0], ask[1], ask[2], seenClaims(person)); err != genealogy.ErrNotFound {
			t.Errorf("%s: removal = %v, want %v", name, err, genealogy.ErrNotFound)
		}
	}
	f.isSaved(t, person)
}
