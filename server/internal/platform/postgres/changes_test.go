package postgres_test

import (
	"context"
	"errors"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func started(t *testing.T) *postgres.Database {
	t.Helper()
	database := open(t, postgrestest.Create(t))
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := database.Connection(t.Context()).Exec(t.Context(), "CREATE TABLE notes (note text)"); err != nil {
		t.Fatal(err)
	}
	return database
}

func write(ctx context.Context, database *postgres.Database) error {
	_, err := database.Connection(ctx).Exec(ctx, "INSERT INTO notes VALUES ('note')")
	return err
}

func countNotes(t *testing.T, database *postgres.Database) int {
	t.Helper()
	var count int
	if err := database.Connection(t.Context()).QueryRow(t.Context(), "SELECT count(*) FROM notes").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func TestMAP006TransactionSavesAllOrNothing(t *testing.T) {
	database, failure := started(t), errors.New("failure")
	for _, want := range []error{failure, nil} {
		err := database.InTransaction(t.Context(), func(ctx context.Context) error {
			if err := write(ctx, database); err != nil {
				return err
			}
			// Work that opens its own transaction is still a part of the first one.
			if err := database.InTransaction(ctx, func(ctx context.Context) error { return write(ctx, database) }); err != nil {
				return err
			}
			if count := countNotes(t, database); count != 0 {
				t.Errorf("others see %d notes before the end", count)
			}
			return want
		})
		if !errors.Is(err, want) {
			t.Errorf("error = %v, want %v", err, want)
		}
		wantCount := 2
		if want != nil {
			wantCount = 0
		}
		if count := countNotes(t, database); count != wantCount {
			t.Errorf("%d notes after the result %v, want %d", count, want, wantCount)
		}
	}
}

func TestMAP006RecordOutsideATransactionIsRefused(t *testing.T) {
	err := started(t).Record(t.Context(), postgres.Change{Tree: shared.NewID(), User: shared.NewID(), Subject: shared.NewID(), Command: "create_tree"})
	if !errors.Is(err, postgres.ErrNoTransaction) {
		t.Errorf("error = %v, want %v", err, postgres.ErrNoTransaction)
	}
}
