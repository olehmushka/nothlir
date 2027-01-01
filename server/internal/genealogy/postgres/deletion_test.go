package postgres_test

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func (f fixture) linksOf(t *testing.T, tree, person shared.ID) genealogy.Links {
	t.Helper()
	links, err := f.people.Links(t.Context(), f.user, tree, person)
	if err != nil {
		t.Fatal(err)
	}
	return links
}

// linkIDs are what the user says to have seen.
func linkIDs(links genealogy.Links) []shared.ID {
	var ids []shared.ID
	for _, link := range links.Parentages {
		ids = append(ids, link.ID)
	}
	for _, union := range links.Unions {
		ids = append(ids, union.ID)
	}
	return ids
}

// deleted deletes the person with the links that they have now.
func (f fixture) deleted(t *testing.T, tree, person shared.ID) {
	t.Helper()
	if _, err := f.people.Delete(t.Context(), f.user, tree, person, linkIDs(f.linksOf(t, tree, person))); err != nil {
		t.Fatal(err)
	}
}

// twoFamilies enters the family in ONT-027. Each person has only a given name.
func (f fixture) twoFamilies(t *testing.T, tree shared.ID) map[string]shared.ID {
	t.Helper()
	family := map[string]shared.ID{}
	for _, name := range []string{"Alice", "Bob", "Kevin", "Elizabeth", "Chen", "Ann", "Antony", "Nicole", "David"} {
		family[name] = f.add(t, tree, named("", name)).ID
	}
	for _, link := range [][2]string{
		{"Chen", "Alice"}, {"Chen", "Bob"}, {"Ann", "Alice"}, {"Ann", "Bob"},
		{"Antony", "Kevin"}, {"Antony", "Elizabeth"}, {"Nicole", "Kevin"}, {"Nicole", "Elizabeth"},
	} {
		f.linked(t, tree, family[link[0]], family[link[1]], "birth")
	}
	for _, couple := range [][2]string{{"Chen", "Nicole"}, {"Ann", "Antony"}, {"Ann", "David"}} {
		f.united(t, tree, family[couple[0]], family[couple[1]], "marriage")
	}
	return family
}

// GEN-017, ONT-027
func TestGEN017ONT027OnlyThePersonAndTheirLinksAreLost(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	family := f.twoFamilies(t, tree)
	links := f.linksOf(t, tree, family["Antony"])
	var names []string
	for _, person := range links.People {
		names = append(names, person.Name.FullName)
	}
	slices.Sort(names)
	if want := []string{"Ann", "Elizabeth", "Kevin"}; !slices.Equal(names, want) {
		t.Errorf("people with a link = %v, want %v", names, want)
	}
	var parents []shared.ID
	for _, link := range links.Parentages {
		if link.Child != family["Antony"] {
			t.Errorf("parentage = %+v, want a parent of Antony", link)
		}
		parents = append(parents, link.Parent)
	}
	if len(parents) != 2 || !slices.Contains(parents, family["Kevin"]) || !slices.Contains(parents, family["Elizabeth"]) {
		t.Errorf("parents = %v, want Kevin and Elizabeth", parents)
	}
	if want := []genealogy.Union{f.unionOf(t, tree, family["Ann"], family["Antony"])}; !reflect.DeepEqual(links.Unions, want) {
		t.Errorf("unions = %+v, want %+v", links.Unions, want)
	}

	f.deleted(t, tree, family["Antony"])
	if got := f.parts(t, tree); len(got) != 8 {
		t.Errorf("%d people stay, want 8", len(got))
	}
	left := f.linksOf(t, tree, family["Ann"])
	if want := []genealogy.Union{f.unionOf(t, tree, family["Ann"], family["David"])}; !reflect.DeepEqual(left.Unions, want) || len(left.Parentages) != 2 {
		t.Errorf("links of Ann = %+v, want two parents and %+v", left, want)
	}
}

// GEN-017
func TestGEN017PersonWithoutAnyLinkLeftStays(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	family := f.twoFamilies(t, tree)
	for _, name := range []string{"Antony", "Nicole", "Elizabeth"} {
		f.deleted(t, tree, family[name])
	}
	if links := f.linksOf(t, tree, family["Kevin"]); len(links.People)+len(links.Parentages)+len(links.Unions) != 0 {
		t.Errorf("links of Kevin = %+v, want none", links)
	}
	if got := f.person(t, tree, family["Kevin"]); got.ID != family["Kevin"] {
		t.Errorf("person = %+v, want Kevin", got)
	}
	f.finds(t, tree, "Kevin", f.person(t, tree, family["Kevin"]))
}

// MAP-003
func TestMAP003DeletedPersonIsLikeOneWhoNeverExisted(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	bob, ann, maya := f.add(t, tree, olena()), f.someone(t, tree, "female"), f.someone(t, tree, "")
	link := f.linked(t, tree, ann, bob.ID, "birth")
	own := f.linked(t, tree, bob.ID, maya, "adoptive")
	union := f.united(t, tree, bob.ID, maya, "marriage")
	f.deleted(t, tree, bob.ID)
	records, people := len(f.recordsOf(t, tree)), f.count(t, "people")

	birth := "birth"
	for name, ask := range map[string]func(ctx context.Context, person shared.ID) error{
		"reading": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.Get(ctx, f.user, tree, person)
			return err
		},
		"links": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.Links(ctx, f.user, tree, person)
			return err
		},
		"people around": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.Around(ctx, f.user, tree, person, 3)
			return err
		},
		"deletion": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.Delete(ctx, f.user, tree, person, nil)
			return err
		},
		"new name": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.AddName(ctx, f.user, tree, person, nameValues("birth", "Bob"))
			return err
		},
		"changed name": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.ChangeName(ctx, f.user, tree, person, bob.Names[0].ID, 1, nameValues("birth", "Bob"))
			return err
		},
		"deleted name": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.DeleteName(ctx, f.user, tree, person, bob.Names[0].ID, 1)
			return err
		},
		"main name": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.ChooseMainName(ctx, f.user, tree, person, 1, bob.Names[0].ID)
			return err
		},
		"sex": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.ChangeSex(ctx, f.user, tree, person, seen(bob.Sex), nil)
			return err
		},
		"first person": func(ctx context.Context, person shared.ID) error {
			_, err := f.people.ChooseFirstPerson(ctx, f.user, tree, 2, person)
			return err
		},
		"new parent": func(ctx context.Context, person shared.ID) error {
			_, err := f.link(tree, person, ann, birth)(ctx)
			return err
		},
		"new child": func(ctx context.Context, person shared.ID) error {
			_, err := f.link(tree, maya, person, birth)(ctx)
			return err
		},
		"new union": func(ctx context.Context, person shared.ID) error {
			_, err := f.unite(ctx, tree, person, ann, "")
			return err
		},
		"new partner": func(ctx context.Context, person shared.ID) error {
			_, err := f.unite(ctx, tree, ann, person, "")
			return err
		},
		"relative of the person": func(ctx context.Context, person shared.ID) error {
			_, err := f.relate(ctx, tree, person, withNew(genealogy.NewRelativeValues{Relation: "partner"}, ""))
			return err
		},
		"person as a relative": func(ctx context.Context, person shared.ID) error {
			_, err := f.relate(ctx, tree, ann, withExisting(genealogy.NewRelativeValues{Relation: "partner"}, person))
			return err
		},
		"person as a shared parent": func(ctx context.Context, person shared.ID) error {
			values := genealogy.NewRelativeValues{Relation: "sibling", SharedParents: []shared.ID{person}}
			_, err := f.relate(ctx, tree, ann, withNew(values, ""))
			return err
		},
		// These name only the link. A link that never existed has the same answer.
		"changed link": func(ctx context.Context, _ shared.ID) error {
			_, err := f.changeKind(ctx, tree, link, "step")
			return err
		},
		"deleted link":     func(ctx context.Context, _ shared.ID) error { _, err := f.unlink(ctx, tree, link); return err },
		"deleted own link": func(ctx context.Context, _ shared.ID) error { _, err := f.unlink(ctx, tree, own); return err },
		"changed union": func(ctx context.Context, _ shared.ID) error {
			_, err := f.changeUnion(ctx, tree, union, "")
			return err
		},
		"deleted union": func(ctx context.Context, _ shared.ID) error { _, err := f.separate(ctx, tree, union); return err },
	} {
		for who, person := range map[string]shared.ID{"deleted": bob.ID, "missing": shared.NewID()} {
			// The errors are compared with ==, because a wrapped one could say more.
			if err := ask(t.Context(), person); err != genealogy.ErrNotFound {
				t.Errorf("%s of a %s person: %v, want %v", name, who, err, genealogy.ErrNotFound)
			}
		}
	}
	if got := len(f.recordsOf(t, tree)); got != records {
		t.Errorf("%d records, want %d", got, records)
	}
	if got := f.count(t, "people"); got != people {
		t.Errorf("%d people, want %d", got, people)
	}
}

// MAP-003
func TestMAP003OnlyAMemberDeletesAPersonOrReadsTheLinks(t *testing.T) {
	f := open(t)
	tree, other := f.tree(t), f.tree(t)
	ann := f.someone(t, tree, "")
	for name, ask := range map[string][2]shared.ID{"stranger": {shared.NewID(), tree}, "missing tree": {f.user, shared.NewID()}, "another tree": {f.user, other}} {
		if _, err := f.people.Links(t.Context(), ask[0], ask[1], ann); err != genealogy.ErrNotFound {
			t.Errorf("%s: links = %v, want %v", name, err, genealogy.ErrNotFound)
		}
		// The links are wrong too, but only a member may learn that.
		if _, err := f.people.Delete(t.Context(), ask[0], ask[1], ann, []shared.ID{shared.NewID()}); err != genealogy.ErrNotFound {
			t.Errorf("%s: deletion = %v, want %v", name, err, genealogy.ErrNotFound)
		}
	}
	f.person(t, tree, ann)
}

// GEN-017, GEN-050, GEN-051
func TestGEN017DeletedPersonIsNotInTheListAlsoWhenItIsMadeAgain(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ivan, bondar := f.add(t, tree, named("Коваль", "Іван")), f.add(t, tree, named("Бондар", "Олена"))
	f.add(t, tree, named("Коваль", "Юрій"))
	f.shows(t, tree, "Олена Бондар", "Іван Коваль", "Юрій Коваль")
	f.deleted(t, tree, ivan.ID)
	f.shows(t, tree, "Олена Бондар", "Юрій Коваль")
	f.finds(t, tree, "іван")
	// Another main language makes the list again.
	f.speaks(t, tree, "en", nil)
	f.shows(t, tree, "Олена Бондар", "Юрій Коваль")
	f.finds(t, tree, "іван")
	f.finds(t, tree, "бондар", bondar)
}

// KIN-026
func TestKIN026TreeGetsAnotherFirstPerson(t *testing.T) {
	f := open(t)
	tree, another := f.tree(t), f.tree(t)
	f.add(t, another, olena())
	one, two, three := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	f.isFirst(t, tree, genealogy.FirstPerson{Person: one, Version: 1})
	// Someone who is not the first one changes nothing.
	f.deleted(t, tree, two)
	f.isFirst(t, tree, genealogy.FirstPerson{Person: one, Version: 1})
	four := f.someone(t, tree, "")
	f.deleted(t, tree, one)
	f.isFirst(t, tree, genealogy.FirstPerson{Person: three, Version: 2})
	// MAP-009: a window that still shows the old first person has an old version.
	if _, err := f.people.ChooseFirstPerson(t.Context(), f.user, tree, 1, four); !errors.Is(err, genealogy.ErrChanged) {
		t.Errorf("choice = %v, want %v", err, genealogy.ErrChanged)
	}
	f.deleted(t, tree, three)
	f.deleted(t, tree, four)
	if first, err := f.people.FirstPerson(t.Context(), f.user, tree); err != nil || first != nil {
		t.Errorf("first person = %+v, %v, want none", first, err)
	}
	five := f.someone(t, tree, "")
	f.isFirst(t, tree, genealogy.FirstPerson{Person: five, Version: 1})
}

// GEN-012
func TestGEN012HiddenUnionIsNotDeletedByTheUser(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob, alice := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	f.linked(t, tree, ann, bob, "birth")
	f.linked(t, tree, ann, alice, "birth")
	f.unionOf(t, tree, bob, alice)
	f.deleted(t, tree, alice)
	f.remembers(t, tree, bob, alice, false)
	// ONT-021: the link to Alice does not count, so Ann can get another birth mother. She and Bob become a couple.
	olha := f.someone(t, tree, "female")
	f.linked(t, tree, ann, olha, "birth")
	f.unionOf(t, tree, bob, olha)
}

// ONT-022: a circle that goes through a deleted person is not one.
func TestONT022DeletedPersonIsNobodysAncestor(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	alice, bob, ann := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	f.linked(t, tree, bob, alice, "birth")
	f.linked(t, tree, ann, bob, "birth")
	f.refused(t, tree, alice, ann, "birth", genealogy.ErrOwnAncestor)
	f.deleted(t, tree, bob)
	f.linked(t, tree, alice, ann, "birth")
}

// MAP-009
func TestMAP009DeletionWithAnOldListOfLinksIsRefused(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob, maya := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	f.linked(t, tree, ann, bob, "birth")
	old := linkIDs(f.linksOf(t, tree, ann))
	union := f.united(t, tree, ann, maya, "")
	current := f.linksOf(t, tree, ann)
	both := linkIDs(current)
	records := len(f.recordsOf(t, tree))
	for name, seen := range map[string][]shared.ID{
		"nothing seen":   nil,
		"new union":      old,
		"missing link":   {union.ID},
		"another link":   {old[0], shared.NewID()},
		"one link twice": {old[0], old[0]},
		"one link more":  append(slices.Clone(both), shared.NewID()),
	} {
		got, err := f.people.Delete(t.Context(), f.user, tree, ann, seen)
		if err != genealogy.ErrChanged || !reflect.DeepEqual(got, current) {
			t.Errorf("%s: %+v, %v, want the current links and %v", name, got, err, genealogy.ErrChanged)
		}
	}
	f.person(t, tree, ann)
	if got := len(f.recordsOf(t, tree)); got != records {
		t.Errorf("%d records after refused deletions, want %d", got, records)
	}
	// The order says nothing.
	slices.Reverse(both)
	if _, err := f.people.Delete(t.Context(), f.user, tree, ann, both); err != nil {
		t.Errorf("deletion with the current links: %v", err)
	}
}

// MAP-006
func TestMAP006DeletionHasOneRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	link := f.linked(t, tree, ann, bob, "adoptive")
	union := f.united(t, tree, ann, bob, "marriage")
	before := len(f.recordsOf(t, tree))
	f.deleted(t, tree, ann)
	f.deleted(t, tree, bob)
	want := []record{
		{User: f.user, Command: "delete_person", Subject: ann, Before: map[string]any{
			"version": 1.0, "parentages": []any{link.ID.String()}, "unions": []any{union.ID.String()}, "firstPersonVersion": 1.0,
		}},
		{User: f.user, Command: "delete_person", Subject: bob, Before: map[string]any{
			"version": 1.0, "parentages": []any{}, "unions": []any{}, "firstPersonVersion": 2.0,
		}},
	}
	if got := f.recordsOf(t, tree)[before:]; !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// whileOpen starts the other command while the work has locks, and returns its error after both have ended.
func (f fixture) whileOpen(t *testing.T, work func(context.Context) error, other func(context.Context) error) error {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	done := make(chan error, 1)
	err := f.database.InTransaction(ctx, func(inside context.Context) error {
		if err := work(inside); err != nil {
			return err
		}
		go func() { done <- other(ctx) }()
		f.waitForALock(t)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return <-done
}

// MAP-009: the other window adds a link, or a person, while this one deletes.
func TestMAP009ChangesAtTheSameMomentAsADeletion(t *testing.T) {
	t.Run("new link", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
		err := f.whileOpen(t, func(ctx context.Context) error {
			_, err := f.link(tree, ann, bob, "birth")(ctx)
			return err
		}, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, bob, nil)
			return err
		})
		if err != genealogy.ErrChanged {
			t.Errorf("deletion = %v, want %v", err, genealogy.ErrChanged)
		}
	})
	t.Run("link to the deleted person", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
		err := f.whileOpen(t, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, bob, nil)
			return err
		}, func(ctx context.Context) error {
			_, err := f.link(tree, ann, bob, "birth")(ctx)
			return err
		})
		if err != genealogy.ErrNotFound {
			t.Errorf("link = %v, want %v", err, genealogy.ErrNotFound)
		}
	})
	t.Run("name of the deleted person", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		bob := f.someone(t, tree, "")
		f.shows(t, tree, "-")
		err := f.whileOpen(t, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, bob, nil)
			return err
		}, func(ctx context.Context) error {
			_, err := f.people.AddName(ctx, f.user, tree, bob, nameValues("birth", "Bob"))
			return err
		})
		if err != genealogy.ErrNotFound {
			t.Errorf("name = %v, want %v", err, genealogy.ErrNotFound)
		}
		f.shows(t, tree)
	})
	// KIN-026: the tree must not stay without a first person.
	t.Run("person added while the last one is deleted", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		ann := f.someone(t, tree, "")
		var bob shared.ID
		err := f.whileOpen(t, func(ctx context.Context) error {
			person, err := f.people.Add(ctx, f.user, tree, genealogy.NewPersonValues{})
			bob = person.ID
			return err
		}, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, ann, nil)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		f.isFirst(t, tree, genealogy.FirstPerson{Person: bob, Version: 2})
	})
	t.Run("last person deleted while another one is added", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		ann := f.someone(t, tree, "")
		err := f.whileOpen(t, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, ann, nil)
			return err
		}, func(ctx context.Context) error {
			_, err := f.people.Add(ctx, f.user, tree, genealogy.NewPersonValues{})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if first, err := f.people.FirstPerson(t.Context(), f.user, tree); err != nil || first == nil || first.Person == ann {
			t.Errorf("first person = %+v, %v, want the new one", first, err)
		}
	})
	t.Run("deleted person chosen as the first one", func(t *testing.T) {
		f := open(t)
		tree := f.tree(t)
		ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
		err := f.whileOpen(t, func(ctx context.Context) error {
			_, err := f.people.ChooseFirstPerson(ctx, f.user, tree, 1, bob)
			return err
		}, func(ctx context.Context) error {
			_, err := f.people.Delete(ctx, f.user, tree, bob, nil)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		f.isFirst(t, tree, genealogy.FirstPerson{Person: ann, Version: 3})
	})
}

// MAP-007: the next first person is found without reading the whole tree.
func TestMAP007NextFirstPersonIsReadThroughAnIndex(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	// Without statistics, PostgreSQL expects only a few people and sorts them. It collects them for every large tree.
	f.execute(t, "ANALYZE")
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (COSTS OFF) "+postgres.SelectAddedFirst, tree)
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	if plan := strings.Join(lines, "\n"); !strings.Contains(plan, "people_position") || strings.Contains(plan, "Sort") {
		t.Errorf("people are sorted:\n%s", plan)
	}
}

// D0012: the views must not make it slow to find the links of a few people, also when many people are deleted.
func TestMAP007LinksOfFewPeopleStayFastWithManyDeleted(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	f.execute(t, `INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
		SELECT tree, gen_random_uuid(), id, next, 'open', 1, 'birth'
		FROM (SELECT tree, id, lead(id) OVER (ORDER BY id) AS next FROM nothlir.people) AS people WHERE next IS NOT NULL`)
	f.execute(t, "UPDATE nothlir.people SET deleted_at = now() WHERE position % 2 = 0")
	f.execute(t, "ANALYZE")
	ids := make([]shared.ID, 50)
	for i := range ids {
		ids[i] = shared.NewID()
	}
	for name, ask := range map[string]struct {
		query     string
		arguments []any
	}{
		"parentages": {postgres.SelectParentagesOf, []any{tree, ids}},
		"unions":     {postgres.SelectUnionsOf, []any{tree, ids}},
		"ancestors":  {postgres.SelectIsAncestor, []any{tree, ids[0], ids[1], genealogy.AncestorKinds, nil}},
	} {
		rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (COSTS OFF) "+ask.query, ask.arguments...)
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		for _, table := range []string{"people", "parentages"} {
			if plan := strings.Join(lines, "\n"); strings.Contains(plan, fmt.Sprintf("Seq Scan on %s", table)) {
				t.Errorf("%s: all rows of %s are read:\n%s", name, table, plan)
			}
		}
	}
}
