package measure_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

func person(id int, name string) invent.Person {
	return invent.Person{ID: id, Sex: invent.Female, NameForms: []invent.NameForm{
		{Language: "en", GivenName: name, Surname: "Example"},
		{Language: "uk", GivenName: name + "-uk", Surname: "Example-uk"},
	}}
}

func parentages(child int, parents ...int) []invent.Object {
	var objects []invent.Object
	for _, parent := range parents {
		objects = append(objects, invent.Parentage{Child: child, Parent: parent, Kind: "birth"})
	}
	return objects
}

// read loads the objects and returns the English given names around each centre person, in the order of the alphabet.
func read(t *testing.T, objects []invent.Object, centres ...int) [][]string {
	t.Helper()
	var result [][]string
	err := measure.InSchema(t.Context(), postgrestest.Create(t), func(ctx context.Context, connection *pgx.Conn) error {
		if _, err := measure.Load(ctx, connection, slices.Values(objects)); err != nil {
			return err
		}
		for _, centre := range centres {
			people, err := measure.Read(ctx, connection, measure.UUID(centre))
			if err != nil {
				return err
			}
			var names []string
			for _, p := range people {
				if len(p.NameForms) != 2 || p.NameForms[1].GivenName != p.NameForms[0].GivenName+"-uk" {
					t.Errorf("person %x has the name forms %v, want one in English and one in Ukrainian", p.ID, p.NameForms)
					continue
				}
				names = append(names, p.NameForms[0].GivenName)
			}
			slices.Sort(names)
			result = append(result, names)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// ONT-027: the two families are joined twice. Fay and Gil share all four grandparents, and Hal is their child, so every
// great-grandparent of Hal is reached by two paths.
func TestReadGivesEachPersonOnce(t *testing.T) {
	const (
		alice = iota + 1
		bob
		kevin
		elizabeth
		chen
		ann
		antony
		nicole
		david
		fay
		gil
		hal
	)
	objects := []invent.Object{
		person(alice, "Alice"), person(bob, "Bob"), person(kevin, "Kevin"), person(elizabeth, "Elizabeth"),
		person(chen, "Chen"), person(ann, "Ann"), person(antony, "Antony"), person(nicole, "Nicole"), person(david, "David"),
		person(fay, "Fay"), person(gil, "Gil"), person(hal, "Hal"),
		invent.Union{Partners: [2]int{alice, bob}}, invent.Union{Partners: [2]int{kevin, elizabeth}},
		invent.Union{Partners: [2]int{chen, nicole}}, invent.Union{Partners: [2]int{ann, antony}},
		invent.Union{Partners: [2]int{ann, david}},
	}
	for _, links := range [][]invent.Object{
		parentages(chen, alice, bob), parentages(ann, alice, bob),
		parentages(antony, kevin, elizabeth), parentages(nicole, kevin, elizabeth),
		parentages(fay, chen, nicole), parentages(gil, ann, antony), parentages(hal, fay, gil),
	} {
		objects = append(objects, links...)
	}

	tests := []struct {
		centre int
		want   []string
	}{
		{alice, []string{"Alice", "Ann", "Antony", "Bob", "Chen", "David", "Fay", "Gil", "Hal", "Nicole"}},
		// Chen is only a brother, so he and his wife Nicole are not here.
		{ann, []string{"Alice", "Ann", "Antony", "Bob", "David", "Gil", "Hal"}},
		// The union is stored as Ann and David. It must also be found from David.
		{david, []string{"Ann", "David"}},
		{hal, []string{"Alice", "Ann", "Antony", "Bob", "Chen", "David", "Elizabeth", "Fay", "Gil", "Hal", "Kevin", "Nicole"}},
	}
	var centres []int
	for _, tt := range tests {
		centres = append(centres, tt.centre)
	}
	for i, got := range read(t, objects, centres...) {
		if !slices.Equal(got, tests[i].want) {
			t.Errorf("around person %d: got %v, want %v", tests[i].centre, got, tests[i].want)
		}
	}
}

func TestReadStopsAfterFourGenerations(t *testing.T) {
	// A is the parent of B, B is the parent of C, and so on.
	var objects []invent.Object
	for i := range 11 {
		objects = append(objects, person(i+1, string(rune('A'+i))))
		if i > 0 {
			objects = append(objects, parentages(i+1, i)...)
		}
	}
	want := []string{"B", "C", "D", "E", "F", "G", "H", "I", "J"}
	if got := read(t, objects, 6)[0]; !slices.Equal(got, want) {
		t.Errorf("around F: got %v, want %v", got, want)
	}
}

func schemas(t *testing.T, databaseURL string) []string {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	rows, err := connection.Query(t.Context(), "SELECT nspname::text FROM pg_namespace WHERE nspname LIKE 'measure%'")
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestSchemaIsDeletedAfterFailure(t *testing.T) {
	tests := map[string]func(context.Context, context.CancelFunc, *pgx.Conn) error{
		"a read fails": func(ctx context.Context, _ context.CancelFunc, connection *pgx.Conn) error {
			if _, err := connection.Exec(ctx, "DROP TABLE unions"); err != nil {
				t.Error(err)
			}
			_, err := measure.Read(ctx, connection, measure.UUID(1))
			return err
		},
		// pgx closes the connection when the user presses Ctrl+C during a query.
		"the user stops the command": func(ctx context.Context, cancel context.CancelFunc, connection *pgx.Conn) error {
			time.AfterFunc(100*time.Millisecond, cancel)
			_, err := connection.Exec(ctx, "SELECT pg_sleep(60)")
			return err
		},
	}
	for name, work := range tests {
		t.Run(name, func(t *testing.T) {
			databaseURL := postgrestest.Create(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			err := measure.InSchema(ctx, databaseURL, func(ctx context.Context, connection *pgx.Conn) error {
				if _, err := measure.Load(ctx, connection, invent.Tree(100, 1)); err != nil {
					t.Error(err)
				}
				if len(schemas(t, databaseURL)) != 1 {
					t.Error("the schema is not in the database during the work, so this test proves nothing")
				}
				return work(ctx, cancel, connection)
			})
			if err == nil {
				t.Error("the failure is not reported")
			}
			if left := schemas(t, databaseURL); len(left) > 0 {
				t.Errorf("these schemas are left: %v", left)
			}
		})
	}
}

func TestSummarize(t *testing.T) {
	var times []time.Duration
	for i := range 200 {
		times = append(times, time.Duration(200-i)*time.Millisecond)
	}
	want := measure.Summary{Middle: 100 * time.Millisecond, P95: 190 * time.Millisecond, Slowest: 200 * time.Millisecond}
	if got := measure.Summarize(times); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// MAP-007: the slowest read must take under one second. Exactly one second is too slow.
func TestCheckLimit(t *testing.T) {
	if err := (measure.Summary{Slowest: time.Second - 1}).Check(time.Second); err != nil {
		t.Errorf("just under the limit: %v", err)
	}
	if err := (measure.Summary{Slowest: time.Second}).Check(time.Second); !errors.Is(err, measure.ErrTooSlow) {
		t.Errorf("at the limit: error = %v, want %v", err, measure.ErrTooSlow)
	}
}

// D0008: the same number always gives the same UUIDv7, and two numbers never give the same one.
func TestUUID(t *testing.T) {
	seen := map[[16]byte]int{}
	for number := range 100_000 {
		id := measure.UUID(number)
		if id != measure.UUID(number) {
			t.Fatalf("%d gives two different UUIDs", number)
		}
		if other, ok := seen[id]; ok {
			t.Fatalf("%d and %d give the same UUID", number, other)
		}
		seen[id] = number
		if id[6]>>4 != 7 || id[8]>>6 != 0b10 {
			t.Fatalf("%d gives %x, which is not a UUIDv7", number, id)
		}
	}
}
