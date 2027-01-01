package postgres_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// namedPlaces are the only files that may read the tables with the deleted people in them, such as
// "internal/genealogy/postgres/store.go". Only the list of deleted people and the restore need that (D0012).
var namedPlaces = []string{"internal/genealogy/postgres/restoration.go"}

var (
	hiddenTable = regexp.MustCompile(`(?i)nothlir"?\."?(people|parentages|unions)\b`)
	// A command that writes names its table directly after one of these.
	writing = regexp.MustCompile(`(?i)(INSERT\s+INTO|UPDATE|DELETE\s+FROM)\s+$`)
)

// directReads returns each place in the code that reads a table of people or links, and not its view.
func directReads(code string) []string {
	var reads []string
	for _, found := range hiddenTable.FindAllStringIndex(code, -1) {
		if !writing.MatchString(code[:found[0]]) {
			reads = append(reads, code[max(0, found[0]-20):found[1]])
		}
	}
	return reads
}

// D0012: a query that forgets the views would show deleted people.
func TestD0012OnlyTheNamedPlacesReadTheTablesWithoutTheViews(t *testing.T) {
	const root = "../../.."
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Fatalf("the test looks in the wrong folder: %v", err)
	}
	files, usesViews := 0, false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files++
		usesViews = usesViews || strings.Contains(string(code), "nothlir.current_people")
		name, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		for _, place := range namedPlaces {
			if filepath.ToSlash(name) == place {
				return nil
			}
		}
		for _, read := range directReads(string(code)) {
			t.Errorf("%s reads a table without its view: %q", name, read)
		}
		return nil
	})
	if err != nil || files == 0 || !usesViews {
		t.Errorf("%d files, views are used = %v, %v", files, usesViews, err)
	}
}

func TestDirectReadsAreFound(t *testing.T) {
	for code, want := range map[string]int{
		"SELECT id FROM nothlir.people WHERE tree = $1":     1,
		"SELECT id\nFROM a JOIN nothlir.parentages ON true": 1,
		"select id from a, nothlir.unions":                  1,
		"INSERT INTO a SELECT id FROM nothlir.people":       1,
		"DELETE FROM a USING nothlir.people":                1,
		"SELECT id FROM nothlir.current_people":             0,
		"SELECT id FROM nothlir.people_list_entries":        0,
		"INSERT INTO nothlir.people (tree) VALUES ($1)":     0,
		"UPDATE nothlir.unions SET id = $1":                 0,
		"DELETE FROM nothlir.parentages WHERE id = $1":      0,
	} {
		if got := directReads(code); len(got) != want {
			t.Errorf("%q: reads = %q, want %d", code, got, want)
		}
	}
}
