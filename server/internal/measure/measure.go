// Package measure finds out how fast PostgreSQL reads a large tree. Single people and the list are read from the real
// tables. The people around one person are read from tables that are only for this test. When E003 brings the real
// parentages and unions, that test should use them instead.
package measure

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	mathrand "math/rand/v2"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/invent"
)

// dropTimeout is long enough to delete a million people, but the command does not wait forever for a lock.
const dropTimeout = time.Minute

// ErrTooSlow means that a read did not stay under the limit.
var ErrTooSlow = errors.New("the slowest read is too slow")

// ErrAddress means that the address of the database is not valid.
var ErrAddress = errors.New("the address of the database is not valid")

// InSchema makes a new schema, and calls work with a connection that uses it. It always deletes the schema at the end,
// also when work fails or the context is cancelled.
func InSchema(ctx context.Context, databaseURL string, work func(context.Context, *pgx.Conn) error) (err error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		// The cause can repeat a part of the address, and so a part of the password.
		return ErrAddress
	}
	connection, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("cannot connect to the database: %w", err)
	}
	defer connection.Close(context.WithoutCancel(ctx))

	// The name is new each time, so the command never deletes something that it did not make.
	schema := "measure_" + strings.ToLower(rand.Text())
	defer func() { err = errors.Join(err, drop(context.WithoutCancel(ctx), config, schema)) }()
	if _, err := connection.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		return fmt.Errorf("cannot create the schema: %w", err)
	}
	if _, err := connection.Exec(ctx, "SET search_path TO "+schema); err != nil {
		return fmt.Errorf("cannot use the schema: %w", err)
	}
	return work(ctx, connection)
}

// drop uses a new connection, because pgx closes the old one when its context is cancelled during a query.
func drop(ctx context.Context, config *pgx.ConnConfig, schema string) error {
	ctx, cancel := context.WithTimeout(ctx, dropTimeout)
	defer cancel()
	connection, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("cannot connect to delete the schema %s: %w", schema, err)
	}
	defer connection.Close(ctx)
	if _, err := connection.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE"); err != nil {
		return fmt.Errorf("cannot delete the schema %s: %w", schema, err)
	}
	return nil
}

const createTables = `
CREATE TABLE people (id uuid NOT NULL, sex text NOT NULL);
CREATE TABLE name_forms (person uuid NOT NULL, language text NOT NULL, given_name text NOT NULL, surname text NOT NULL);
CREATE TABLE parentages (child uuid NOT NULL, parent uuid NOT NULL, kind text NOT NULL);
CREATE TABLE unions (first_partner uuid NOT NULL, second_partner uuid NOT NULL);`

// Loading is faster when the indexes come after the rows. Without ANALYZE, PostgreSQL knows nothing about the new rows and
// may read a whole table.
const createIndexes = `
ALTER TABLE people ADD PRIMARY KEY (id);
ALTER TABLE name_forms ADD PRIMARY KEY (person, language);
ALTER TABLE parentages ADD PRIMARY KEY (child, parent);
CREATE INDEX ON parentages (parent);
ALTER TABLE unions ADD PRIMARY KEY (first_partner, second_partner);
CREATE INDEX ON unions (second_partner);
ANALYZE people, name_forms, parentages, unions;`

// Load makes the tables, fills them and returns the number of people. It goes through the objects once for each table,
// because one connection can copy into only one table at a time.
func Load(ctx context.Context, connection *pgx.Conn, objects iter.Seq[invent.Object]) (int, error) {
	if _, err := connection.Exec(ctx, createTables); err != nil {
		return 0, fmt.Errorf("cannot create the tables: %w", err)
	}
	people, err := copyRows(ctx, connection, "people", []string{"id", "sex"}, objects,
		func(p invent.Person, yield func(...any) bool) bool { return yield(UUID(p.ID), string(p.Sex)) })
	if err != nil {
		return 0, err
	}
	_, err = copyRows(ctx, connection, "name_forms", []string{"person", "language", "given_name", "surname"}, objects,
		func(p invent.Person, yield func(...any) bool) bool {
			for _, form := range p.NameForms {
				if !yield(UUID(p.ID), form.Language, form.GivenName, form.Surname) {
					return false
				}
			}
			return true
		})
	if err != nil {
		return 0, err
	}
	_, err = copyRows(ctx, connection, "parentages", []string{"child", "parent", "kind"}, objects,
		func(p invent.Parentage, yield func(...any) bool) bool {
			return yield(UUID(p.Child), UUID(p.Parent), p.Kind)
		})
	if err != nil {
		return 0, err
	}
	_, err = copyRows(ctx, connection, "unions", []string{"first_partner", "second_partner"}, objects,
		func(u invent.Union, yield func(...any) bool) bool {
			return yield(UUID(u.Partners[0]), UUID(u.Partners[1]))
		})
	if err != nil {
		return 0, err
	}
	if _, err := connection.Exec(ctx, createIndexes); err != nil {
		return 0, fmt.Errorf("cannot create the indexes: %w", err)
	}
	return people, nil
}

// copyRows fills one table from the objects of type T. The function rows gives the rows of one object, and returns false
// when yield does.
func copyRows[T invent.Object](ctx context.Context, connection *pgx.Conn, table string, columns []string,
	objects iter.Seq[invent.Object], rows func(object T, yield func(...any) bool) bool,
) (int, error) {
	next, stop := iter.Pull(func(yield func([]any) bool) {
		for object := range objects {
			if o, ok := object.(T); ok && !rows(o, func(values ...any) bool { return yield(values) }) {
				return
			}
		}
	})
	defer stop()
	count, err := connection.CopyFrom(ctx, pgx.Identifier{table}, columns, pgx.CopyFromFunc(func() ([]any, error) {
		// After the last row, next returns nil, and nil ends the copy.
		row, _ := next()
		return row, nil
	}))
	if err != nil {
		return 0, fmt.Errorf("cannot load the table %s: %w", table, err)
	}
	return int(count), nil
}

// Person is what a read gives for each person.
type Person struct {
	ID        [16]byte
	NameForms []invent.NameForm
}

// UNION, unlike UNION ALL, removes a row that is already there. So a person who is reached by two paths comes back once.
const readPeople = `
WITH RECURSIVE ancestors (person, generation) AS (
	SELECT $1::uuid, 0
	UNION
	SELECT parentages.parent, generation + 1
	FROM ancestors JOIN parentages ON parentages.child = ancestors.person
	WHERE generation < 4
), descendants (person, generation) AS (
	SELECT $1::uuid, 0
	UNION
	SELECT parentages.child, generation + 1
	FROM descendants JOIN parentages ON parentages.parent = descendants.person
	WHERE generation < 4
), line AS (
	SELECT person FROM ancestors
	UNION
	SELECT person FROM descendants
), around AS (
	SELECT person FROM line
	UNION
	SELECT second_partner FROM line JOIN unions ON first_partner = person
	UNION
	SELECT first_partner FROM line JOIN unions ON second_partner = person
)
SELECT people.id, language, given_name, surname
FROM around
JOIN people ON people.id = around.person
JOIN name_forms ON name_forms.person = people.id
ORDER BY people.id, language`

// Read returns the person, four generations of ancestors, four of descendants, and the partners of all of them. Everybody
// comes once, with all name forms.
func Read(ctx context.Context, connection *pgx.Conn, centre [16]byte) ([]Person, error) {
	rows, err := connection.Query(ctx, readPeople, centre)
	if err != nil {
		return nil, err
	}
	var people []Person
	var id [16]byte
	var form invent.NameForm
	_, err = pgx.ForEachRow(rows, []any{&id, &form.Language, &form.GivenName, &form.Surname}, func() error {
		if len(people) == 0 || people[len(people)-1].ID != id {
			people = append(people, Person{ID: id})
		}
		last := &people[len(people)-1]
		last.NameForms = append(last.NameForms, form)
		return nil
	})
	return people, err
}

// TimeReads reads around random people, one after another, and returns the time of each read. The people have the numbers
// from 1 to people. The same seed gives the same choice.
func TimeReads(ctx context.Context, connection *pgx.Conn, people, reads int, seed uint64) ([]time.Duration, error) {
	random := mathrand.New(mathrand.NewPCG(seed, 0))
	times := make([]time.Duration, 0, reads)
	for range reads {
		number := random.IntN(people) + 1
		start := time.Now()
		found, err := Read(ctx, connection, UUID(number))
		times = append(times, time.Since(start))
		if err != nil {
			return nil, fmt.Errorf("cannot read around person %d: %w", number, err)
		}
		// Finding nothing is fast, so it must not count as a good result.
		if len(found) == 0 {
			return nil, fmt.Errorf("person %d is not in the database", number)
		}
	}
	return times, nil
}

// Summary describes many times with three of them.
type Summary struct {
	// Half of the times are not above Middle, and 95% are not above P95.
	Middle, P95, Slowest time.Duration
}

// Summarize needs at least one time.
func Summarize(times []time.Duration) Summary {
	sorted := slices.Sorted(slices.Values(times))
	at := func(percent int) time.Duration { return sorted[(len(sorted)*percent+99)/100-1] }
	return Summary{Middle: at(50), P95: at(95), Slowest: at(100)}
}

// Check returns ErrTooSlow if the slowest time is not under the limit.
func (s Summary) Check(limit time.Duration) error {
	if s.Slowest >= limit {
		return fmt.Errorf("%w: it took %v, and the limit is %v", ErrTooSlow, s.Slowest, limit)
	}
	return nil
}

// UUID turns the number of an invented person into a UUIDv7, in the same way each time. The time in it grows by one
// millisecond with each number, as if the people were added one after another.
func UUID(number int) [16]byte {
	const start = 1_767_225_600_000 // The first millisecond of 2026.
	random := mathrand.New(mathrand.NewPCG(uint64(number), 0))
	var id [16]byte
	// The first 6 bytes are the time. The next 2 are random, and so are the last 8.
	binary.BigEndian.PutUint64(id[:8], uint64(start+number)<<16|random.Uint64()&0xffff)
	binary.BigEndian.PutUint64(id[8:], random.Uint64())
	id[6] = id[6]&0x0f | 0x70 // Version 7.
	id[8] = id[8]&0x3f | 0x80 // The variant that RFC 9562 defines.
	return id
}
