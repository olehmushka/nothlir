package main

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

func checkNoSchema(t *testing.T, databaseURL string) {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	var left int
	const count = "SELECT count(*) FROM pg_namespace WHERE nspname LIKE 'measure%'"
	if err := connection.QueryRow(t.Context(), count).Scan(&left); err != nil {
		t.Fatal(err)
	}
	if left != 0 {
		t.Errorf("%d schemas are left", left)
	}
}

func TestPrintsTimes(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	var out bytes.Buffer
	if err := run(t.Context(), []string{"-people", "1000"}, databaseURL, time.Minute, &out); err != nil {
		t.Fatal(err)
	}
	const (
		duration = `[0-9.]+(µs|ms|s)`
		summary  = `middle ` + duration + `, 95% ` + duration + `, slowest ` + duration
	)
	for _, line := range []string{
		`people: +1000`, `load: +` + duration, `reads: +200`,
		`middle: +` + duration, `95%: +` + duration, `slowest: +` + duration,
		`load people: +` + duration, `make list: +` + duration,
		`one person: +` + summary, `first part: +` + summary, `middle part: +` + summary,
		`one letter: +` + summary, `surname: +` + summary,
	} {
		if !regexp.MustCompile(`(?m)^` + line + `$`).Match(out.Bytes()) {
			t.Errorf("no line %q in:\n%s", line, &out)
		}
	}
	checkNoSchema(t, databaseURL)
}

// MAP-007: the command fails when a read is too slow. It still prints the times, so people see how slow.
func TestFailsWhenReadsAreSlow(t *testing.T) {
	databaseURL := postgrestest.Create(t)
	var out bytes.Buffer
	err := run(t.Context(), []string{"-people", "1000"}, databaseURL, time.Nanosecond, &out)
	if !errors.Is(err, measure.ErrTooSlow) {
		t.Errorf("error = %v, want %v", err, measure.ErrTooSlow)
	}
	if !strings.Contains(out.String(), "slowest:") {
		t.Errorf("the times are not printed: %s", &out)
	}
	checkNoSchema(t, databaseURL)
}

// MAP-007: each kind of read has the limit, and a slow one does not hide the times of the others.
func TestFailsWhenReadsOfPeopleAreSlow(t *testing.T) {
	var out bytes.Buffer
	err := measurePeople(t.Context(), postgrestest.Create(t), 1000, time.Nanosecond, &out)
	if !errors.Is(err, measure.ErrTooSlow) {
		t.Fatalf("error = %v, want %v", err, measure.ErrTooSlow)
	}
	for _, kind := range measure.Kinds {
		if !strings.Contains(err.Error(), string(kind)) || !strings.Contains(out.String(), string(kind)+":") {
			t.Errorf("%s is not in the error %q or not in the output:\n%s", kind, err, &out)
		}
	}
}

func TestRefusesWrongArguments(t *testing.T) {
	for _, args := range [][]string{{"-people", "0"}, {"-people", "many"}, {"1000"}} {
		if err := run(t.Context(), args, "postgres://127.0.0.1:1/none", time.Second, &bytes.Buffer{}); err == nil ||
			strings.Contains(err.Error(), "connect") {
			t.Errorf("%v: error = %v, want one about the arguments", args, err)
		}
	}
}

func TestWrongAddressDoesNotShowThePassword(t *testing.T) {
	for _, address := range []string{"", "postgres://nothlir:secret@127.0.0.1:wrong/nothlir"} {
		err := run(t.Context(), nil, address, time.Second, &bytes.Buffer{})
		if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), "NOTHLIR_DATABASE_URL") {
			t.Errorf("error = %v, want the name of the variable and no password", err)
		}
	}
}
