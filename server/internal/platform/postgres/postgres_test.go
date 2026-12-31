package postgres_test

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3/lock"

	"github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

func open(t *testing.T, databaseURL string) *postgres.Database {
	t.Helper()
	database, err := postgres.New(databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(database.Close)
	return database
}

// history returns one line for each migration that the database remembers.
func history(t *testing.T, databaseURL string) []string {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	rows, err := connection.Query(t.Context(), "SELECT v::text FROM goose_db_version v ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return lines
}

func hasSchema(t *testing.T, databaseURL string) bool {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	var exists bool
	if err := connection.QueryRow(t.Context(), "SELECT to_regnamespace('nothlir') IS NOT NULL").Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestStartAppliesMigrationsOnce(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	if err := open(t, databaseURL).Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	if !hasSchema(t, databaseURL) {
		t.Fatal("the first start did not create the schema nothlir")
	}
	first := history(t, databaseURL)

	if err := open(t, databaseURL).Start(t.Context()); err != nil {
		t.Fatalf("second start: %v", err)
	}
	if second := history(t, databaseURL); !slices.Equal(first, second) {
		t.Errorf("the second start changed the history from %v to %v", first, second)
	}
}

func TestServersStartTogether(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	databases := []*postgres.Database{open(t, databaseURL), open(t, databaseURL)}
	begin, results := make(chan struct{}), make(chan error, len(databases))
	for _, database := range databases {
		go func() {
			<-begin
			results <- database.Start(t.Context())
		}()
	}
	close(begin)
	for range databases {
		if err := <-results; err != nil {
			t.Errorf("start: %v", err)
		}
	}
}

// Two servers rarely collide by chance, so this test holds the lock like a server that is still busy.
func TestStartWaitsForAnotherServer(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	other, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close(t.Context())
	if _, err := other.Exec(t.Context(), "SELECT pg_advisory_lock($1)", lock.DefaultLockID); err != nil {
		t.Fatal(err)
	}

	database := open(t, databaseURL)
	started := make(chan error, 1)
	go func() { started <- database.Start(t.Context()) }()
	select {
	case err := <-started:
		t.Fatalf("the server did not wait for the lock: %v", err)
	case <-time.After(500 * time.Millisecond):
	}
	if _, err := other.Exec(t.Context(), "SELECT pg_advisory_unlock($1)", lock.DefaultLockID); err != nil {
		t.Fatal(err)
	}
	if err := <-started; err != nil {
		t.Errorf("start: %v", err)
	}
}

func TestInvalidAddressDoesNotShowThePassword(t *testing.T) {
	for _, address := range []string{
		"postgres://nothlir:secret@127.0.0.1:wrong/nothlir",
		"postgres://nothlir:sec/ret@127.0.0.1/nothlir",
		"host=127.0.0.1 port=wrong password=secret",
	} {
		_, err := postgres.New(address)
		if err == nil {
			t.Errorf("no error for %s", address)
		} else if strings.Contains(err.Error(), "sec") {
			t.Errorf("the error shows the password: %v", err)
		}
	}
}
