package postgres_test

import (
	"errors"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// isFirst fails if the tree has another first person, or none.
func (f fixture) isFirst(t *testing.T, tree shared.ID, want genealogy.FirstPerson) {
	t.Helper()
	if got, err := f.people.FirstPerson(t.Context(), f.user, tree); err != nil || got == nil || *got != want {
		t.Errorf("first person = %+v, %v, want %+v", got, err, want)
	}
}

// KIN-026
func TestKIN026FirstPersonIsTheOneWhoWasAddedFirst(t *testing.T) {
	f := open(t)
	tree, another := f.tree(t), f.tree(t)
	if first, err := f.people.FirstPerson(t.Context(), f.user, tree); err != nil || first != nil {
		t.Errorf("first person of an empty tree = %+v, %v, want none", first, err)
	}
	added := f.add(t, tree, olena())
	f.add(t, tree, olena())
	f.isFirst(t, tree, genealogy.FirstPerson{Person: added.ID, Version: 1})
	if first, err := f.people.FirstPerson(t.Context(), f.user, another); err != nil || first != nil {
		t.Errorf("first person of the other tree = %+v, %v, want none", first, err)
	}
}

// KIN-026
func TestKIN026ChosenFirstPersonStaysAfterARestart(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	f := openAt(t, databaseURL)
	tree := f.tree(t)
	f.add(t, tree, olena())
	second := f.add(t, tree, olena())
	want := genealogy.FirstPerson{Person: second.ID, Version: 2}
	if got, err := f.people.ChooseFirstPerson(t.Context(), f.user, tree, 1, second.ID); err != nil || got != want {
		t.Fatalf("choice = %+v, %v, want %+v", got, err, want)
	}
	f.database.Close()

	restarted := openAt(t, databaseURL)
	restarted.user = f.user
	restarted.isFirst(t, tree, want)
	// A person who is added later does not replace the choice.
	restarted.add(t, tree, olena())
	restarted.isFirst(t, tree, want)
}

// MAP-009, MAP-006
func TestMAP009OldChoiceOfTheFirstPersonIsRefusedAndEachChoiceHasOneRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	one, two := f.add(t, tree, genealogy.NewPersonValues{}), f.add(t, tree, genealogy.NewPersonValues{})
	choose := func(version int64, person shared.ID, want genealogy.FirstPerson, wantError error) {
		t.Helper()
		got, err := f.people.ChooseFirstPerson(t.Context(), f.user, tree, version, person)
		if got != want || !errors.Is(err, wantError) {
			t.Errorf("choice = %+v, %v, want %+v, %v", got, err, want, wantError)
		}
	}
	current := genealogy.FirstPerson{Person: two.ID, Version: 2}
	choose(1, two.ID, current, nil)
	choose(1, one.ID, current, genealogy.ErrChanged)
	choose(3, one.ID, current, genealogy.ErrChanged)
	// The same person again is not a change.
	choose(2, two.ID, current, nil)
	f.isFirst(t, tree, current)
	choose(2, one.ID, genealogy.FirstPerson{Person: one.ID, Version: 3}, nil)

	want := []record{
		{User: f.user, Command: "choose_first_person", Subject: tree, Before: map[string]any{"version": 1.0, "person": one.ID.String()}},
		{User: f.user, Command: "choose_first_person", Subject: tree, Before: map[string]any{"version": 2.0, "person": two.ID.String()}},
	}
	// The first two records are of the added people.
	if got := f.recordsOf(t, tree); len(got) != 4 || !reflect.DeepEqual(got[2:], want) {
		t.Errorf("records = %+v, want two people and %+v", got, want)
	}
}

// MAP-009: two windows choose at the same moment.
func TestMAP009OnlyOneOfTwoChoicesAtOnceIsSaved(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.add(t, tree, genealogy.NewPersonValues{})
	type result struct {
		first genealogy.FirstPerson
		err   error
	}
	results := make(chan result, 2)
	for range 2 {
		person := f.add(t, tree, genealogy.NewPersonValues{})
		go func() {
			first, err := f.people.ChooseFirstPerson(t.Context(), f.user, tree, 1, person.ID)
			results <- result{first, err}
		}()
	}
	one, two := <-results, <-results
	if one.err != nil {
		one, two = two, one
	}
	if one.err != nil || !errors.Is(two.err, genealogy.ErrChanged) || one.first != two.first {
		t.Errorf("results = %+v and %+v, want one choice, and one refusal with the same person", one, two)
	}
}

// KIN-026: two windows add the first two people at the same moment.
func TestKIN026TwoPeopleAtOnceGiveOneFirstPerson(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	begin, results := make(chan struct{}), make(chan error, 2)
	for range 2 {
		go func() {
			<-begin
			_, err := f.people.Add(t.Context(), f.user, tree, olena())
			results <- err
		}()
	}
	close(begin)
	for range 2 {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	first, err := f.people.FirstPerson(t.Context(), f.user, tree)
	if err != nil || first == nil || first.Version != 1 {
		t.Errorf("first person = %+v, %v, want one with the version 1", first, err)
	}
}

// MAP-003
func TestMAP003FirstPersonOfAHiddenTreeIsNotFound(t *testing.T) {
	f := open(t)
	tree, another, empty := f.tree(t), f.tree(t), f.tree(t)
	person, foreign := f.add(t, tree, olena()), f.add(t, another, olena())
	for name, tt := range map[string]struct{ user, tree shared.ID }{
		"stranger":     {shared.NewID(), tree},
		"unknown tree": {f.user, shared.NewID()},
	} {
		// The errors are compared with ==, because a wrapped one could say more.
		if got, err := f.people.FirstPerson(t.Context(), tt.user, tt.tree); err != genealogy.ErrNotFound || got != nil {
			t.Errorf("%s: first person = %+v, %v, want %v", name, got, err, genealogy.ErrNotFound)
		}
		// The version is old, but only a member may learn that.
		if _, err := f.people.ChooseFirstPerson(t.Context(), tt.user, tt.tree, 7, person.ID); err != genealogy.ErrNotFound {
			t.Errorf("%s: choice = %v, want %v", name, err, genealogy.ErrNotFound)
		}
	}
	for name, tt := range map[string]struct{ tree, person shared.ID }{
		"person of another tree":      {tree, foreign.ID},
		"unknown person":              {tree, shared.NewID()},
		"person who is not in a tree": {empty, person.ID},
	} {
		if _, err := f.people.ChooseFirstPerson(t.Context(), f.user, tt.tree, 1, tt.person); err != genealogy.ErrNotFound {
			t.Errorf("%s: choice = %v, want %v", name, err, genealogy.ErrNotFound)
		}
	}
	f.isFirst(t, tree, genealogy.FirstPerson{Person: person.ID, Version: 1})

	// ONT-030: the database refuses it too. 23503 is the code for a broken foreign key.
	_, err := f.database.Connection(t.Context()).Exec(t.Context(), "UPDATE nothlir.first_people SET person = $2 WHERE tree = $1", tree, foreign.ID)
	var refused *pgconn.PgError
	if !errors.As(err, &refused) || refused.Code != "23503" {
		t.Errorf("person of another tree in the database: %v, want a broken foreign key", err)
	}
}
