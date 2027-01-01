package postgres_test

import (
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// lostLink is what the answer must say about a link that did not come back.
type lostLink struct {
	link   genealogy.Parentage
	other  shared.ID
	reason error
}

// restored restores the person, and fails if other links were lost than these.
func (f fixture) restored(t *testing.T, tree, person shared.ID, want ...lostLink) genealogy.Person {
	t.Helper()
	got, err := f.people.Restore(t.Context(), f.user, tree, person)
	if err != nil {
		t.Fatal(err)
	}
	var lost []lostLink
	for _, link := range got.Lost {
		lost = append(lost, lostLink{link.Parentage, link.Other.ID, link.Reason})
	}
	if !reflect.DeepEqual(lost, want) {
		t.Errorf("lost links = %+v, want %+v", lost, want)
	}
	return got.Person
}

// deletedPeople reads the whole list of deleted people, and checks that each part but the last one is full.
func (f fixture) deletedPeople(t *testing.T, tree shared.ID) []genealogy.DeletedPerson {
	t.Helper()
	var (
		people []genealogy.DeletedPerson
		after  *genealogy.DeletedPlace
	)
	for {
		part, err := f.people.Deleted(t.Context(), f.user, tree, after)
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

func (f fixture) hasDeleted(t *testing.T, tree shared.ID, want ...shared.ID) {
	t.Helper()
	var got []shared.ID
	for _, person := range f.deletedPeople(t, tree) {
		got = append(got, person.ID)
	}
	if !slices.Equal(got, want) {
		t.Errorf("deleted people = %v, want %v", got, want)
	}
}

// GEN-026
func TestGEN026UnionIsBackWhenBothPartnersAre(t *testing.T) {
	for name, order := range map[string][2]string{"Ann first": {"Ann", "Antony"}, "Antony first": {"Antony", "Ann"}} {
		t.Run(name, func(t *testing.T) {
			f := open(t)
			tree := f.tree(t)
			family := f.twoFamilies(t, tree)
			first, second := family[order[0]], family[order[1]]
			firstLinks, secondLinks := f.linksOf(t, tree, first), f.linksOf(t, tree, second)
			union := f.unionOf(t, tree, first, second)
			f.deleted(t, tree, family["Ann"])
			f.deleted(t, tree, family["Antony"])

			f.restored(t, tree, first)
			if got := f.linksOf(t, tree, first); slices.Contains(linkIDs(got), union.ID) || len(linkIDs(got)) != len(linkIDs(firstLinks))-1 {
				t.Errorf("links of %s = %+v, want all but the union", order[0], got)
			}
			f.restored(t, tree, second)
			if got := f.linksOf(t, tree, first); !slices.Equal(linkIDs(got), linkIDs(firstLinks)) {
				t.Errorf("links of %s = %+v, want %+v", order[0], got, firstLinks)
			}
			if got := f.linksOf(t, tree, second); !slices.Equal(linkIDs(got), linkIDs(secondLinks)) {
				t.Errorf("links of %s = %+v, want %+v", order[1], got, secondLinks)
			}
			if got := f.unionOf(t, tree, first, second); !reflect.DeepEqual(got, union) {
				t.Errorf("union = %+v, want %+v", got, union)
			}
			f.hasDeleted(t, tree)
		})
	}
}

// GEN-026, ONT-022: each of the two links of Bob is allowed alone, so the one that was added first comes back.
func TestGEN026ONT022RestoredPersonMakesNoCircle(t *testing.T) {
	for _, motherFirst := range []bool{true, false} {
		f := open(t)
		tree := f.tree(t)
		alice, bob, ann := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "")
		var mother, father genealogy.Parentage
		if motherFirst {
			mother = f.linked(t, tree, bob, alice, "birth")
			father = f.linked(t, tree, ann, bob, "birth")
		} else {
			father = f.linked(t, tree, ann, bob, "birth")
			mother = f.linked(t, tree, bob, alice, "birth")
			// The smallest ID says nothing about the order.
			small := shared.ID{15: 1}
			f.execute(t, "UPDATE nothlir.parentages SET id = $2 WHERE id = $1", mother.ID, small)
			mother.ID = small
		}
		f.deleted(t, tree, bob)
		newer := f.linked(t, tree, alice, ann, "birth")

		kept, lost := mother, lostLink{father, ann, genealogy.ErrOwnAncestor}
		if !motherFirst {
			kept, lost = father, lostLink{mother, alice, genealogy.ErrOwnAncestor}
		}
		f.restored(t, tree, bob, lost)
		f.hasLinks(t, tree, kept.Child, kept)
		f.hasLinks(t, tree, lost.link.Child)
		f.hasLinks(t, tree, alice, newer)

		// The lost link is deleted for good.
		f.deleted(t, tree, ann)
		f.deleted(t, tree, bob)
		f.restored(t, tree, bob)
		f.restored(t, tree, ann)
		f.hasLinks(t, tree, lost.link.Child)
	}
}

// GEN-026, ONT-021
func TestGEN026ONT021RestoredPersonIsNoThirdParentAndNoSecondMother(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, alice := f.someone(t, tree, ""), f.someone(t, tree, "female")
	birth, adoptive := f.linked(t, tree, ann, alice, "birth"), f.linked(t, tree, ann, alice, "adoptive")
	f.deleted(t, tree, alice)
	one, two := f.linked(t, tree, ann, f.someone(t, tree, ""), "birth"), f.linked(t, tree, ann, f.someone(t, tree, ""), "birth")
	f.restored(t, tree, alice, lostLink{birth, ann, genealogy.ErrThirdBirthParent})
	f.hasLinks(t, tree, ann, adoptive, one, two)

	// The child can be the deleted one too. Here the sex changed in the meantime.
	maya, olha, kim := f.someone(t, tree, ""), f.someone(t, tree, "female"), f.someone(t, tree, "")
	older, newer := f.linked(t, tree, maya, olha, "birth"), f.linked(t, tree, maya, kim, "birth")
	f.deleted(t, tree, maya)
	female := "female"
	if _, err := f.people.ChangeSex(t.Context(), f.user, tree, kim, nil, &female); err != nil {
		t.Fatal(err)
	}
	f.restored(t, tree, maya, lostLink{newer, kim, genealogy.ErrSecondBirthMother})
	f.hasLinks(t, tree, maya, older)
}

// GEN-026, GEN-012: nobody entered a new parent, so the two birth parents do not become a couple.
func TestGEN026RestoringMakesNoUnionByItself(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, alice, bob := f.someone(t, tree, ""), f.someone(t, tree, "female"), f.someone(t, tree, "male")
	mother := f.linked(t, tree, ann, alice, "birth")
	f.deleted(t, tree, alice)
	father := f.linked(t, tree, ann, bob, "birth")
	f.restored(t, tree, alice)
	f.hasLinks(t, tree, ann, mother, father)
	f.hasUnions(t, tree, alice)
}

// GEN-026, GEN-015, GEN-050, GEN-051
func TestGEN026RestoredPersonIsInTheListWithTheSameNames(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	person := f.add(t, tree, olena())
	person = f.choose(t, person, person.Names[0].ID)
	f.shows(t, tree, "Олена Бондар")
	f.deleted(t, tree, person.ID)
	f.shows(t, tree)
	if got := f.restored(t, tree, person.ID); !reflect.DeepEqual(got, person) {
		t.Errorf("restored person = %+v, want %+v", got, person)
	}
	f.isSaved(t, person)
	f.shows(t, tree, "Олена Бондар")
	f.finds(t, tree, "olena", person)
	f.finds(t, tree, "коваль", person)
}

// GEN-026
func TestGEN026ListOfDeletedPeopleHasTheNewestFirstAndIsReadInParts(t *testing.T) {
	f := open(t)
	tree, another := f.tree(t), f.tree(t)
	f.hasDeleted(t, tree)
	hidden := f.someone(t, another, "")
	f.deleted(t, another, hidden)
	f.addMany(t, tree, genealogy.ListPartSize)
	// They are older than the others, and all have the same time.
	f.execute(t, "UPDATE nothlir.people SET deleted_at = '2026-12-01 10:00Z' WHERE tree = $1", tree)
	english := "en"
	f.speaks(t, tree, "uk", &english)
	nobody, person := f.someone(t, tree, ""), f.add(t, tree, olena())
	f.choose(t, person, person.Names[1].ID)
	f.someone(t, tree, "")
	before := time.Now().Add(-time.Minute)
	f.deleted(t, tree, person.ID)
	f.deleted(t, tree, nobody)

	got := f.deletedPeople(t, tree)
	if len(got) != genealogy.ListPartSize+2 || got[0].ID != nobody || got[1].ID != person.ID {
		t.Fatalf("%d deleted people = %+v, want the newest first", len(got), got)
	}
	if got[0].Name != nil || got[1].Name == nil || got[1].Name.Parts.Surname != "Коваль" || got[1].SecondName == nil || got[1].SecondName.Parts.Surname != "Koval" {
		t.Errorf("names = %+v and %+v", got[0], got[1])
	}
	if at := got[1].DeletedAt; at.Before(before) || at.After(got[0].DeletedAt) {
		t.Errorf("times = %v and %v, want them in order and after %v", at, got[0].DeletedAt, before)
	}
	seen := map[shared.ID]bool{}
	for _, person := range got {
		seen[person.ID] = true
	}
	if len(seen) != len(got) {
		t.Errorf("%d different people, want %d", len(seen), len(got))
	}
	f.restored(t, tree, nobody)
	if got := f.deletedPeople(t, tree); len(got) != genealogy.ListPartSize+1 || got[0].ID != person.ID {
		t.Errorf("%d deleted people after one is restored", len(got))
	}
}

// KIN-026
func TestKIN026RestoredPersonIsTheFirstOneOnlyInAnEmptyTree(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
	f.deleted(t, tree, ann)
	f.isFirst(t, tree, genealogy.FirstPerson{Person: bob, Version: 2})
	f.restored(t, tree, ann)
	f.isFirst(t, tree, genealogy.FirstPerson{Person: bob, Version: 2})
	f.deleted(t, tree, ann)
	f.deleted(t, tree, bob)
	f.restored(t, tree, ann)
	f.isFirst(t, tree, genealogy.FirstPerson{Person: ann, Version: 1})
}

// MAP-003
func TestMAP003OnlyADeletedPersonIsRestoredAndOnlyByAMember(t *testing.T) {
	f := open(t)
	tree, another := f.tree(t), f.tree(t)
	ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
	f.deleted(t, tree, bob)
	records := len(f.recordsOf(t, tree))
	for name, ask := range map[string][3]shared.ID{
		"not deleted":    {f.user, tree, ann},
		"missing person": {f.user, tree, shared.NewID()},
		"another tree":   {f.user, another, bob},
		"missing tree":   {f.user, shared.NewID(), bob},
		"stranger":       {shared.NewID(), tree, bob},
	} {
		// The errors are compared with ==, because a wrapped one could say more.
		if _, err := f.people.Restore(t.Context(), ask[0], ask[1], ask[2]); err != genealogy.ErrNotFound {
			t.Errorf("%s: %v, want %v", name, err, genealogy.ErrNotFound)
		}
	}
	for name, ask := range map[string][2]shared.ID{"missing tree": {f.user, shared.NewID()}, "stranger": {shared.NewID(), tree}} {
		if part, err := f.people.Deleted(t.Context(), ask[0], ask[1], nil); err != genealogy.ErrNotFound || len(part.People) != 0 {
			t.Errorf("%s: list = %+v, %v, want %v", name, part, err, genealogy.ErrNotFound)
		}
	}
	if got := len(f.recordsOf(t, tree)); got != records {
		t.Errorf("%d records, want %d", got, records)
	}
	f.hasDeleted(t, tree, bob)
}

// MAP-006
func TestMAP006RestoringAndEachLostLinkHaveOneRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, maya, alice := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "female")
	lost := []lostLink{
		{f.linked(t, tree, ann, alice, "birth"), ann, genealogy.ErrSecondBirthMother},
		{f.linked(t, tree, maya, alice, "birth"), maya, genealogy.ErrSecondBirthMother},
	}
	f.linked(t, tree, maya, alice, "foster")
	f.deleted(t, tree, alice)
	olha := f.someone(t, tree, "female")
	f.linked(t, tree, ann, olha, "birth")
	f.linked(t, tree, maya, olha, "birth")
	deletedAt := f.deletedPeople(t, tree)[0].DeletedAt
	before := len(f.recordsOf(t, tree))
	f.restored(t, tree, alice, lost...)
	want := []record{{User: f.user, Command: "restore_person", Subject: alice, Before: map[string]any{
		"deletedAt": deletedAt.UTC().Format(time.RFC3339Nano),
	}}}
	for _, link := range lost {
		want = append(want, record{User: f.user, Command: "delete_parentage", Subject: link.link.ID, Before: map[string]any{
			"child": link.other.String(), "parent": alice.String(), "status": "open", "version": 1.0, "kind": "birth",
		}})
	}
	if got := f.recordsOf(t, tree)[before:]; !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// ONT-022: the other window adds a link that makes a circle together with the restored ones.
func TestONT022RestoringWaitsForANewLink(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	alice, bob, ann := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	f.linked(t, tree, bob, alice, "birth")
	f.linked(t, tree, ann, bob, "birth")
	f.deleted(t, tree, bob)
	var restored genealogy.Restored
	err := f.whileOpen(t, func(ctx context.Context) error {
		_, err := f.link(tree, alice, ann, "birth")(ctx)
		return err
	}, func(ctx context.Context) (err error) {
		restored, err = f.people.Restore(ctx, f.user, tree, bob)
		return err
	})
	if err != nil || len(restored.Lost) != 1 {
		t.Errorf("restored = %+v, %v, want one lost link", restored, err)
	}
}

func TestGEN026PersonIsRestoredOnceByTwoWindows(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann := f.someone(t, tree, "")
	f.deleted(t, tree, ann)
	restore := func(ctx context.Context) error {
		_, err := f.people.Restore(ctx, f.user, tree, ann)
		return err
	}
	if err := f.whileOpen(t, restore, restore); err != genealogy.ErrNotFound {
		t.Errorf("second restoring = %v, want %v", err, genealogy.ErrNotFound)
	}
}

// MAP-007: PostgreSQL can sort the deleted people when there are few, but must not read the others.
func TestMAP007DeletedPeopleAreReadThroughAnIndex(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	f.execute(t, "UPDATE nothlir.people SET deleted_at = now() WHERE position % 10 = 0")
	f.execute(t, "ANALYZE")
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (COSTS OFF) "+postgres.SelectDeletedPart,
		tree, pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, shared.ID{}, genealogy.ListPartSize+1)
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if plan := strings.Join(lines, "\n"); !strings.Contains(plan, "people_deleted") || strings.Contains(plan, "Seq Scan") {
		t.Errorf("other people are read too:\n%s", plan)
	}
}
