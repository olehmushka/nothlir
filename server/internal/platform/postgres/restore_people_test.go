package postgres_test

import (
	"database/sql"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/pressly/goose/v3"

	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

// GEN-026: the links here are older than their order, which is in the migration 12.
func TestGEN026OldLinksKeepTheOrderInWhichTheyWereAdded(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	old, err := sql.Open("pgx", databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer old.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, old, os.DirFS("migrations"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := provider.UpTo(t.Context(), 11); err != nil {
		t.Fatal(err)
	}
	// The order of the IDs is not the order of the records. One link has no record, and comes last.
	_, err = old.ExecContext(t.Context(), `
		INSERT INTO nothlir.trees (id, name, owner, main_language, version)
		VALUES ('00000000-0000-0000-0000-000000000001', 'Koval', gen_random_uuid(), 'uk', 1);
		INSERT INTO nothlir.people (tree, id, version)
		SELECT '00000000-0000-0000-0000-000000000001', ('00000000-0000-0000-0000-0000000000a' || number)::uuid, 1 FROM generate_series(0, 5) AS number;
		INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
		SELECT '00000000-0000-0000-0000-000000000001', ('00000000-0000-0000-0000-0000000000b' || number)::uuid,
			'00000000-0000-0000-0000-0000000000a0', ('00000000-0000-0000-0000-0000000000a' || number + 1)::uuid, 'open', 1, 'adoptive'
		FROM generate_series(0, 3) AS number;
		INSERT INTO nothlir.changes (tree, id, changed_by, changed_at, command, subject)
		SELECT '00000000-0000-0000-0000-000000000001', gen_random_uuid(), gen_random_uuid(), changed_at::timestamptz, command, subject::uuid
		FROM (VALUES
			('2026-12-01 10:00Z', 'change_parentage', '00000000-0000-0000-0000-0000000000b1'),
			('2026-12-02 10:00Z', 'add_parentage', '00000000-0000-0000-0000-0000000000b3'),
			('2026-12-03 10:00Z', 'add_parentage', '00000000-0000-0000-0000-0000000000b1'),
			('2026-12-04 10:00Z', 'add_parentage', '00000000-0000-0000-0000-0000000000b2')
		) AS records (changed_at, command, subject)`)
	if err != nil {
		t.Fatal(err)
	}

	database := open(t, databaseURL)
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	// A new link comes after all of them.
	if _, err := database.Connection(t.Context()).Exec(t.Context(), `INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
		VALUES ('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000b4', '00000000-0000-0000-0000-0000000000a0',
			'00000000-0000-0000-0000-0000000000a5', 'open', 1, 'adoptive')`); err != nil {
		t.Fatal(err)
	}
	rows, _ := database.Connection(t.Context()).Query(t.Context(), "SELECT right(id::text, 2) FROM nothlir.current_parentages ORDER BY position")
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"b3", "b1", "b2", "b0", "b4"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("links = %v, %v, want %v", got, err, want)
	}
}
