package postgres_test

import (
	"errors"
	"reflect"
	"testing"

	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	"github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

func open(t *testing.T) (*postgres.Store, *platform.Database) {
	t.Helper()
	database, err := platform.New(postgrestest.Create(t))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	return postgres.NewStore(database), database
}

func add(t *testing.T, store *postgres.Store, owner shared.ID, name string, second *string) trees.Tree {
	t.Helper()
	tree, err := trees.New(owner, name, "uk", second)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Add(t.Context(), tree); err != nil {
		t.Fatal(err)
	}
	return tree
}

func TestTRE009ATreeIsTheSameAfterItIsSaved(t *testing.T) {
	store, _ := open(t)
	english := "en"
	for _, second := range []*string{nil, &english} {
		want := add(t, store, shared.NewID(), "Родина Коваль", second)
		got, err := store.Tree(t.Context(), want.ID)
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Errorf("tree = %+v, %v, want %+v", got, err, want)
		}
	}
}

func TestUnknownTreeIsNotFound(t *testing.T) {
	store, _ := open(t)
	if _, err := store.Tree(t.Context(), shared.NewID()); !errors.Is(err, trees.ErrNotFound) {
		t.Errorf("error = %v, want %v", err, trees.ErrNotFound)
	}
}

func TestTRE001AUserHasAnyNumberOfTreesAndSeesOnlyTheirs(t *testing.T) {
	store, _ := open(t)
	owner := shared.NewID()
	if list, err := store.TreesOf(t.Context(), owner); err != nil || len(list) != 0 {
		t.Errorf("trees = %v, %v, want none", list, err)
	}
	last := add(t, store, owner, "Melnyk", nil)
	first := add(t, store, owner, "Koval", nil)
	add(t, store, shared.NewID(), "Lysenko", nil)

	list, err := store.TreesOf(t.Context(), owner)
	if want := []trees.Tree{first, last}; err != nil || !reflect.DeepEqual(list, want) {
		t.Errorf("trees = %+v, %v, want %+v", list, err, want)
	}
}

func TestTRE001TheDatabaseRefusesATreeWithoutAnOwner(t *testing.T) {
	store, database := open(t)
	tree := add(t, store, shared.NewID(), "Koval", nil)
	if _, err := database.Connection(t.Context()).Exec(t.Context(), "UPDATE nothlir.trees SET owner = NULL WHERE id = $1", tree.ID.String()); err == nil {
		t.Error("the tree has no owner now")
	}
}
