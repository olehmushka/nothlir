package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestPrintsOneObjectOnEachLine(t *testing.T) {
	var out bytes.Buffer
	if err := run([]string{"-people", "100", "-seed", "1"}, &out); err != nil {
		t.Fatal(err)
	}
	fields := map[string][]string{
		"person":    {"id", "sex", "nameForms"},
		"parentage": {"child", "parent", "kind"},
		"union":     {"partners"},
	}
	count := map[string]int{}
	for line := range bytes.Lines(out.Bytes()) {
		var object map[string]any
		if err := json.Unmarshal(line, &object); err != nil {
			t.Fatalf("%s: %v", line, err)
		}
		kind, _ := object["type"].(string)
		count[kind]++
		for _, field := range fields[kind] {
			if object[field] == nil {
				t.Errorf("%s has no %q", line, field)
			}
		}
	}
	if count["person"] != 100 || count["parentage"] == 0 || count["union"] == 0 || len(count) != 3 {
		t.Errorf("got %v, want 100 people, and some parentages and unions", count)
	}
}

func TestRefusesWrongArguments(t *testing.T) {
	for _, args := range [][]string{{"-people", "-1"}, {"-people", "many"}, {"1000"}} {
		if err := run(args, &bytes.Buffer{}); err == nil {
			t.Errorf("%v: no error", args)
		}
	}
}

type fullDisk struct{}

var errFull = errors.New("the disk is full")

func (fullDisk) Write([]byte) (int, error) { return 0, errFull }

func TestReportsFailedWrite(t *testing.T) {
	if err := run([]string{"-people", "1000"}, fullDisk{}); !errors.Is(err, errFull) {
		t.Errorf("error = %v, want %v", err, errFull)
	}
}
