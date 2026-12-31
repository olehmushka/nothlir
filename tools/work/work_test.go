package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// valid returns a small repository that passes every check.
func valid() map[string]string {
	return map[string]string{
		"spec/library.md": "# Library\n\n## Requirements\n\n### LIB-001: A card expires\n\nAfter one year.\n\n" +
			"```markdown\n### LIB-999: Only an example\n```\n\n### LIB-002: A card has an owner\n\nExactly one.\n\n## Open questions\n\nNone.\n",
		"docs/decisions/D0001-store.md": "---\nid: D0001\ntitle: Use a store\nstatus: accepted\n---\n\n## Context\n\nWhy.\n\n## Decision\n\nThe store.\n",
		"work/milestones/M01-first.md":  "---\nid: M01\ntitle: Lend books\nstatus: todo\n---\n\n## Goal\n\nLend.\n\n## Done when\n\n- [ ] It lends\n",
		"work/epics/E001-cards.md":      "---\nid: E001\ntitle: Manage cards\nmilestone: M01\nstatus: todo\n---\n\n## Goal\n\nCards work.\n\n## Done when\n\n- [ ] Cards work\n",
		"work/tasks/T0001-owner.md":     task("T0001", "done", "[]", "[LIB-002]"),
		"work/tasks/T0002-expiry.md":    task("T0002", "todo", "[T0001]", "[LIB-001]"),
		"work/tasks/T0003-report.md":    task("T0003", "todo", "[T0002]", "[]"),
		"server/owner_test.go":          "package server\n\n// LIB-002: a card has one owner.\n",
	}
}

func task(id, status, depends, spec string) string {
	box := "[ ]"
	if status == "done" {
		box = "[x]"
	}
	return "---\nid: " + id + "\ntitle: Do " + id + "\nepic: E001\nstatus: " + status + "\ndepends: " + depends +
		"\nspec: " + spec + "\ndecisions: [D0001]\n---\n\n## Goal\n\nG.\n\n## Scope\n\n- S\n\n## Acceptance criteria\n\n- " +
		box + " Works\n\n## Verify\n\n```sh\ntrue\n```\n"
}

func build(t *testing.T, files map[string]string) *repository {
	t.Helper()
	root := t.TempDir()
	for path, text := range files {
		full := filepath.Join(root, path)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	repo, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func TestCheckAcceptsValidRepository(t *testing.T) {
	files := valid()
	if problems, warnings := build(t, files).check(); len(problems)+len(warnings) > 0 {
		t.Fatalf("unexpected: %q %q", problems, warnings)
	}
	for path := range files {
		files[path] = strings.ReplaceAll(files[path], "\n", "\r\n")
	}
	if problems, _ := build(t, files).check(); len(problems) > 0 {
		t.Fatalf("with Windows line endings: %q", problems)
	}
}

func TestCheckReportsProblems(t *testing.T) {
	const second = "work/tasks/T0002-expiry.md"
	replace := func(path, old, new string) func(map[string]string) {
		return func(files map[string]string) {
			if !strings.Contains(files[path], old) {
				panic("nothing to replace: " + old)
			}
			files[path] = strings.Replace(files[path], old, new, 1)
		}
	}
	add := func(path, text string) func(map[string]string) {
		return func(files map[string]string) { files[path] = text }
	}
	for name, test := range map[string]struct {
		change func(map[string]string)
		want   string
	}{
		"bad file name":        {add("work/tasks/T1-x.md", ""), "file name must match"},
		"no fields":            {add("work/tasks/T0009-x.md", "hello"), "must start with fields"},
		"id differs":           {replace(second, "id: T0002", "id: T0005"), "the file name says T0002"},
		"duplicate id":         {add("work/tasks/T0002-other.md", task("T0002", "todo", "[]", "[]")), "already used by"},
		"unknown status":       {replace(second, "status: todo", "status: doing"), "must be one of"},
		"unknown field":        {replace(second, "epic: E001", "epic: E001\nowner: me"), `unknown field "owner"`},
		"missing field":        {replace(second, "spec: [LIB-001]\n", ""), `field "spec" is missing`},
		"not a list":           {replace(second, "[LIB-001]", "LIB-001"), "must be a list"},
		"missing section":      {replace(second, "## Scope", "## Range"), `section "Scope" is missing`},
		"no criteria":          {replace(second, "- [ ] Works", "Works"), "needs at least one"},
		"open criteria":        {replace("work/tasks/T0001-owner.md", "[x]", "[ ]"), "has open items"},
		"unknown epic":         {replace(second, "E001", "E009"), "epic E009 does not exist"},
		"unknown milestone":    {replace("work/epics/E001-cards.md", "M01", "M09"), "milestone M09 does not exist"},
		"epic closed early":    {replace("work/epics/E001-cards.md", "todo", "dropped"), "its epic E001 is dropped"},
		"unknown dependency":   {replace(second, "[T0001]", "[T0008]"), "T0008, which does not exist"},
		"dropped dependency":   {replace("work/tasks/T0001-owner.md", "status: done", "status: dropped"), "which was dropped"},
		"done too early":       {replace("work/tasks/T0001-owner.md", "depends: []", "depends: [T0003]"), "is done, but depends on T0003"},
		"circle":               {replace(second, "[T0001]", "[T0003]"), "T0002 -> T0003 -> T0002"},
		"unknown requirement":  {replace(second, "LIB-001", "LIB-007"), "requirement LIB-007 does not exist"},
		"fenced requirement":   {replace(second, "LIB-001", "LIB-999"), "requirement LIB-999 does not exist"},
		"retired requirement":  {replace("spec/library.md", "A card expires", "A card expires (retired)"), "LIB-001 is retired"},
		"repeated requirement": {replace("spec/library.md", "LIB-002", "LIB-001"), "LIB-001 is already defined"},
		"shared prefix":        {add("spec/other.md", "### LIB-003: X\n"), "prefix LIB belongs to"},
		"bad requirement":      {add("spec/other.md", "## OTH-1 X\n"), "must look like"},
		"unknown decision":     {replace(second, "D0001", "D0009"), "decision D0009 does not exist"},
		"superseded decision":  {replace("docs/decisions/D0001-store.md", "accepted", "superseded"), "D0001 is superseded"},
		"broken link":          {add("README.md", "[a](nowhere.md#x) `[b](code.md)` [c](https://example.com)\n"), "broken link to nowhere.md#x"},
	} {
		t.Run(name, func(t *testing.T) {
			files := valid()
			test.change(files)
			problems, _ := build(t, files).check()
			if !strings.Contains(strings.Join(problems, "\n"), test.want) {
				t.Fatalf("want a problem with %q, got %q", test.want, problems)
			}
		})
	}
}

func TestCheckFindsRequirementsMissingFromSpec(t *testing.T) {
	const second, done = "work/tasks/T0002-expiry.md", "work/tasks/T0001-owner.md"
	for name, test := range map[string]struct {
		path, old, new string
		want           []string
	}{
		"in the criteria": {second, "] Works", "] LIB-002: works, and LIB-002 again", []string{second + ": names LIB-002, which is not in its spec"}},
		"in the title":    {second, "title: Do", "title: LIB-002 Do", []string{second + ": names LIB-002, which is not in its spec"}},
		"in a code block": {second, "\ntrue\n", "\ntest LIB-002\n", []string{second + ": names LIB-002, which is not in its spec"}},
		"does not exist":  {second, "] Works", "] LIB-007: works", []string{second + ": names LIB-007, which is not in its spec"}},
		"in the spec":     {second, "] Works", "] LIB-001: works", nil},
		"not a prefix":    {second, "] Works", "] SHA-256 works", nil},
		"in a done task":  {done, "] Works", "] LIB-001: works", nil},
	} {
		t.Run(name, func(t *testing.T) {
			files := valid()
			changed := strings.Replace(files[test.path], test.old, test.new, 1)
			if changed == files[test.path] {
				t.Fatalf("nothing to replace: %q", test.old)
			}
			files[test.path] = changed
			if problems, _ := build(t, files).check(); !slices.Equal(problems, test.want) {
				t.Fatalf("want %q, got %q", test.want, problems)
			}
		})
	}
}

func TestCheckFindsRequirementsWithoutTest(t *testing.T) {
	const text = "// LIB-002: a card has one owner.\n"
	missing := []string{"work/tasks/T0001-owner.md: is done, but no test names LIB-002"}
	for path, want := range map[string][]string{
		"server/a_test.go":                   nil,
		"web/src/a.test.ts":                  nil,
		"web/src/a.test.tsx":                 nil,
		"e2e/tests/a.spec.ts":                nil,
		"tools/other/a_test.go":              nil,
		"server/a.go":                        missing,
		"web/node_modules/lib/a.test.ts":     missing,
		"server/vendor/lib/a_test.go":        missing,
		"tools/work/a_test.go":               missing,
		"tools/work/internal/deep/a_test.go": missing,
	} {
		t.Run(path, func(t *testing.T) {
			files := valid()
			delete(files, "server/owner_test.go")
			files[path] = text
			if problems, _ := build(t, files).check(); !slices.Equal(problems, want) {
				t.Fatalf("want %q, got %q", want, problems)
			}
		})
	}
	t.Run("longer number", func(t *testing.T) {
		files := valid()
		files["server/owner_test.go"] = "// LIB-0021\n"
		if problems, _ := build(t, files).check(); !slices.Equal(problems, missing) {
			t.Fatalf("want %q, got %q", missing, problems)
		}
	})
	t.Run("retired requirement", func(t *testing.T) {
		files := valid()
		delete(files, "server/owner_test.go")
		files["spec/library.md"] = strings.Replace(files["spec/library.md"], "A card has an owner", "A card has an owner (retired)", 1)
		if problems, _ := build(t, files).check(); len(problems) > 0 {
			t.Fatalf("unexpected: %q", problems)
		}
	})
}

func TestCheckWarnsAboutLargeContext(t *testing.T) {
	files := valid()
	files["spec/library.md"] = strings.Replace(files["spec/library.md"], "After one year.", strings.Repeat("Line.\n", 301), 1)
	_, warnings := build(t, files).check()
	if len(warnings) != 1 || !strings.Contains(warnings[0], "T0002") {
		t.Fatalf("want one warning about T0002, got %q", warnings)
	}
}

func TestNextListsOnlyReadyTasks(t *testing.T) {
	var out strings.Builder
	build(t, valid()).next(&out, nil, nil)
	if out.String() != "T0002  Do T0002\n" {
		t.Fatalf("got %q", out.String())
	}
}

func TestBoard(t *testing.T) {
	var out strings.Builder
	build(t, valid()).board(&out)
	want := "M01  Lend books (todo)\n  E001  Manage cards (todo, 1 of 3 tasks done)\n    T0002  Do T0002\n    T0003  Do T0003 (after T0002)\n"
	if out.String() != want {
		t.Fatalf("got %q", out.String())
	}
}

func TestContextHoldsOnlyWhatTheTaskNeeds(t *testing.T) {
	repo := build(t, valid())
	text, err := repo.context("T0002")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"# T0002: Do T0002", "Cards work.", "After one year.", "LIB-999", "The store.", "spec/library.md"} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	for _, unwanted := range []string{"Exactly one.", "Open questions", "NOT READY", "Why."} {
		if strings.Contains(text, unwanted) {
			t.Errorf("unwanted %q in:\n%s", unwanted, text)
		}
	}
	if text, _ := repo.context("T0003"); !strings.Contains(text, "NOT READY: T0002") {
		t.Errorf("T0003 is not marked as waiting:\n%s", text)
	}
	if _, err := repo.context("T0404"); err == nil {
		t.Error("want an error for an unknown task")
	}
}

func TestContextPrintsTheModelOfEachSpecFileOnce(t *testing.T) {
	files := valid()
	files["spec/library.md"] = "# Library\n\n## Model\n\nA card is an entity.\n\n## Commands and events\n\nIssue card.\n\n" +
		"## Links to other contexts\n\nNo links.\n\n" + strings.TrimPrefix(files["spec/library.md"], "# Library\n\n")
	files["spec/ontology.md"] = "# Ontology\n\n## Things\n\nA reader is a human.\n\n## Claims\n\nA reader has a name.\n\n" +
		"## Event types\n\nBirth.\n\n## Rules\n\n### ONT-001: A name may change\n\nAt any time.\n"
	files["spec/map.md"] = "# Map\n\n## Model\n\n## Rules\n\n### MAP-001: Plain rule\n\nNo model here.\n"
	files["work/tasks/T0002-expiry.md"] = task("T0002", "todo", "[]", "[LIB-001, ONT-001, LIB-002, MAP-001]")
	text, err := build(t, files).context("T0002")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"### Model\n\nA card is an entity.\n\nFrom spec/library.md\n",
		"### Commands and events\n\nIssue card.\n\nFrom spec/library.md\n",
		"### Things\n\nA reader is a human.\n\nFrom spec/ontology.md\n",
		"### Claims\n\nA reader has a name.\n\nFrom spec/ontology.md\n",
	} {
		if strings.Count(text, want) != 1 {
			t.Errorf("want %q once in:\n%s", want, text)
		}
	}
	// The map has an empty model, so only the library prints this heading.
	if got := strings.Count(text, "### Model"); got != 1 {
		t.Errorf("want one model heading, got %d in:\n%s", got, text)
	}
	for _, unwanted := range []string{"No links.", "Birth."} {
		if strings.Contains(text, unwanted) {
			t.Errorf("unwanted %q in:\n%s", unwanted, text)
		}
	}
}

func TestContextHasNoEmptyModelHeading(t *testing.T) {
	text, err := build(t, valid()).context("T0002")
	if err != nil {
		t.Fatal(err)
	}
	for _, unwanted := range []string{"# Domain terms", "### Model", "### Commands", "### Things", "### Claims"} {
		if strings.Contains(text, unwanted) {
			t.Errorf("unwanted %q in:\n%s", unwanted, text)
		}
	}
}

// The rules that code must follow are in the "Decision" section of the real decisions, so context prints them.
func TestContextHasTheBindingRulesOfRealDecisions(t *testing.T) {
	root, err := findRoot()
	if err != nil {
		t.Fatal(err)
	}
	repo, err := load(root)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{
		"T0003": "The domain must not depend on PostgreSQL.",
		"T0004": "One place in the client must set both.",
	} {
		text, err := repo.context(id)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(text, want) {
			t.Errorf("%s: missing %q in:\n%s", id, want, text)
		}
	}
}
