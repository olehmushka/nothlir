package postgres_test

import (
	"database/sql"
	"os"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"

	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

// KIN-026: the trees here are older than the table of first people, which is in the migration 10.
func TestKIN026OldTreesGetTheirFirstPerson(t *testing.T) {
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
	if _, err := provider.UpTo(t.Context(), 9); err != nil {
		t.Fatal(err)
	}
	// In the first tree, the smallest ID was added last, and the person who was added first was changed last. In the second
	// tree, nobody has a record. The third tree is empty.
	_, err = old.ExecContext(t.Context(), `
		INSERT INTO nothlir.trees (id, name, owner, main_language, version)
		SELECT ('00000000-0000-0000-0000-00000000000' || tree)::uuid, 'Koval', gen_random_uuid(), 'uk', 1 FROM generate_series(1, 3) AS tree;
		INSERT INTO nothlir.people (tree, id, version) VALUES
			('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a1', 1),
			('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a2', 1),
			('00000000-0000-0000-0000-000000000001', '00000000-0000-0000-0000-0000000000a3', 1),
			('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-0000000000b2', 1),
			('00000000-0000-0000-0000-000000000002', '00000000-0000-0000-0000-0000000000b1', 1);
		INSERT INTO nothlir.changes (tree, id, changed_by, changed_at, command, subject)
		SELECT '00000000-0000-0000-0000-000000000001', gen_random_uuid(), gen_random_uuid(), changed_at::timestamptz, command, subject::uuid
		FROM (VALUES
			('2026-12-01 10:00Z', 'set_sex', '00000000-0000-0000-0000-0000000000a3'),
			('2026-12-02 10:00Z', 'add_person', '00000000-0000-0000-0000-0000000000a2'),
			('2026-12-03 10:00Z', 'add_person', '00000000-0000-0000-0000-0000000000a3'),
			('2026-12-04 10:00Z', 'add_person', '00000000-0000-0000-0000-0000000000a1'),
			('2026-12-05 10:00Z', 'choose_main_name', '00000000-0000-0000-0000-0000000000a2')
		) AS records (changed_at, command, subject)`)
	if err != nil {
		t.Fatal(err)
	}

	database := open(t, databaseURL)
	if err := database.Start(t.Context()); err != nil {
		t.Fatal(err)
	}
	rows, _ := database.Connection(t.Context()).Query(t.Context(),
		"SELECT right(tree::text, 1) || ' ' || right(person::text, 2) || ' ' || version FROM nothlir.first_people ORDER BY tree")
	got, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if want := []string{"1 a2 1", "2 b1 1"}; err != nil || !reflect.DeepEqual(got, want) {
		t.Errorf("first people = %v, %v, want %v", got, err, want)
	}
}
