package main

import (
	"bytes"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

func TestPrintsTimes(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	if err := run(t.Context(), []string{"-people", "1000"}, postgrestest.Create(t), time.Minute, &out); err != nil {
		t.Fatal(err)
	}
	const (
		duration = `[0-9.]+(µs|ms|s)`
		summary  = `middle ` + duration + `, 95% ` + duration + `, slowest ` + duration
		largest  = `, largest [1-9][0-9]* people`
	)
	for _, line := range []string{
		`people: +1000`, `load: +` + duration, `make list: +` + duration, `reads: +200 of each kind`,
		`one person: +` + summary, `first part: +` + summary, `middle part: +` + summary,
		`one letter: +` + summary, `surname: +` + summary,
		`tree view: +` + summary + largest, `relatives: +` + summary + largest, `four generations: +` + summary + largest,
	} {
		if !regexp.MustCompile(`(?m)^` + line + `$`).Match(out.Bytes()) {
			t.Errorf("no line %q in:\n%s", line, &out)
		}
	}
}

// MAP-007: each kind of read has the limit, and a slow one does not hide the times of the others.
func TestFailsWhenReadsAreSlow(t *testing.T) {
	t.Parallel()
	var out bytes.Buffer
	err := run(t.Context(), []string{"-people", "1000"}, postgrestest.Create(t), time.Nanosecond, &out)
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
