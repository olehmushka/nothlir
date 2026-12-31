package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	platform "github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	"github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

// These tests run the commands on the real database, because only it can prove what is saved together.

func openService(t *testing.T) (*trees.Service, *postgres.Store, *platform.Database) {
	t.Helper()
	store, database := open(t)
	return trees.NewService(store, store, database), store, database
}

type record struct {
	User      shared.ID
	Command   string
	Subject   shared.ID
	Before    map[string]any
	ChangedAt time.Time
}

// recordsOf returns the recorded changes of a tree, the oldest first.
func recordsOf(t *testing.T, database *platform.Database, tree shared.ID) []record {
	t.Helper()
	rows, _ := database.Connection(t.Context()).Query(t.Context(),
		"SELECT changed_by, command, subject, before, changed_at FROM nothlir.changes WHERE tree = $1 ORDER BY id", tree)
	list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[record])
	if err != nil {
		t.Fatal(err)
	}
	return list
}

func TestMAP006CreatingAndChangingATreeAreRecorded(t *testing.T) {
	service, _, database := openService(t)
	user, english := shared.NewID(), "en"
	begin := time.Now()
	tree, err := service.Create(t.Context(), user, "Коваль", "uk", &english)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.Change(t.Context(), user, tree.ID, tree.Version, "Melnyk", "he", nil); err != nil {
		t.Fatal(err)
	}

	got := recordsOf(t, database, tree.ID)
	for i := range got {
		// The clock of the database can differ a little from the clock of the test.
		if got[i].ChangedAt.Before(begin.Add(-time.Minute)) || got[i].ChangedAt.After(time.Now().Add(time.Minute)) {
			t.Errorf("time = %v", got[i].ChangedAt)
		}
		got[i].ChangedAt = time.Time{}
	}
	want := []record{
		{User: user, Command: "create_tree", Subject: tree.ID},
		{User: user, Command: "change_tree", Subject: tree.ID, Before: map[string]any{
			"name": "Коваль", "mainLanguage": "uk", "secondLanguage": "en", "version": 1.0,
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

func TestMAP006NothingIsSavedWithoutTheRecord(t *testing.T) {
	service, store, database := openService(t)
	user := shared.NewID()
	tree, err := service.Create(t.Context(), user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := database.Connection(t.Context()).Exec(t.Context(), "ALTER TABLE nothlir.changes RENAME TO broken"); err != nil {
		t.Fatal(err)
	}

	if _, err := service.Create(t.Context(), user, "Lysenko", "uk", nil); err == nil {
		t.Error("creating a tree gave no error")
	}
	if _, err := service.Change(t.Context(), user, tree.ID, tree.Version, "Melnyk", "uk", nil); err == nil {
		t.Error("changing a tree gave no error")
	}
	list, err := store.TreesOf(t.Context(), user)
	if want := []trees.Tree{tree}; err != nil || !reflect.DeepEqual(list, want) {
		t.Errorf("trees = %+v, %v, want %+v", list, err, want)
	}
}

func TestMAP009OneOfTheChangesAtTheSameMomentIsSaved(t *testing.T) {
	service, store, database := openService(t)
	// Changes that wait for each other forever must fail the test, and not stop it.
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	user := shared.NewID()
	tree, err := service.Create(ctx, user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}

	type result struct {
		tree trees.Tree
		err  error
	}
	second := make(chan result, 1)
	// The first change stops after it has read the tree, until the second one waits for it.
	err = database.InTransaction(ctx, func(inside context.Context) error {
		first, err := store.TreeForChange(inside, tree.ID)
		if err != nil {
			return err
		}
		go func() {
			got, err := service.Change(ctx, user, tree.ID, tree.Version, "Lysenko", "uk", nil)
			second <- result{got, err}
		}()
		waitForALock(t, database)
		first.Name = "Melnyk"
		first.Version++
		return store.Save(inside, first)
	})
	if err != nil {
		t.Fatal(err)
	}
	got := <-second
	if !errors.Is(got.err, trees.ErrChanged) || got.tree.Name != "Melnyk" {
		t.Errorf("second change = %+v, %v, want the first one and %v", got.tree, got.err, trees.ErrChanged)
	}
	if saved, err := store.Tree(ctx, tree.ID); err != nil || saved.Name != "Melnyk" {
		t.Errorf("tree = %+v, %v", saved, err)
	}

	// The same through the service only, with many changes.
	const count = 10
	begin, results := make(chan struct{}), make(chan error, count)
	for range count {
		go func() {
			<-begin
			_, err := service.Change(ctx, user, tree.ID, got.tree.Version, "Bondar", "uk", nil)
			results <- err
		}()
	}
	close(begin)
	saved := 0
	for range count {
		if err := <-results; err == nil {
			saved++
		} else if !errors.Is(err, trees.ErrChanged) {
			t.Error(err)
		}
	}
	if saved != 1 {
		t.Errorf("%d changes were saved, want 1", saved)
	}
}

// waitForALock returns when a query in this database waits for a lock of another one.
func waitForALock(t *testing.T, database *platform.Database) {
	t.Helper()
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		var waits bool
		if err := database.Connection(t.Context()).QueryRow(t.Context(),
			"SELECT EXISTS (SELECT FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock')").Scan(&waits); err != nil {
			t.Error(err)
			return
		}
		if waits {
			return
		}
	}
	t.Error("the second change did not wait for the first one")
}

func TestTRE009SecondLanguageIsAddedChangedAndRemoved(t *testing.T) {
	service, store, _ := openService(t)
	user, english, hebrew := shared.NewID(), "en", "he"
	tree, err := service.Create(t.Context(), user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, second := range []*string{&english, &hebrew, nil} {
		tree, err = service.Change(t.Context(), user, tree.ID, tree.Version, "Koval", "uk", second)
		if err != nil {
			t.Fatal(err)
		}
		saved, err := store.Tree(t.Context(), tree.ID)
		if err != nil || !reflect.DeepEqual(saved, tree) || !reflect.DeepEqual((*string)(saved.SecondLanguage), second) {
			t.Errorf("tree = %+v, %v, want %+v", saved, err, tree)
		}
	}
}
