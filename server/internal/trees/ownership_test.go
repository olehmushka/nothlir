package trees_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// writesToTrees finds SQL that writes to the table of trees, and pgx.Identifier, which can copy rows into it.
var writesToTrees = regexp.MustCompile(
	`(?i)\b(insert\s+into|update(\s+only)?|delete\s+from(\s+only)?|merge\s+into(\s+only)?|truncate(\s+table)?(\s+only)?|copy)\s+` +
		`("?nothlir"?\s*\.\s*)?"?trees"?(\W|$)|Identifier\{[^}]*"trees"`)

// MAP-001
func TestMAP001OnlyTreesWritesToItsTable(t *testing.T) {
	const root = "../../"
	own := filepath.Join(root, "internal", "trees") + string(filepath.Separator)
	found := false
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		code, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if !writesToTrees.Match(code) {
			return nil
		}
		if strings.HasPrefix(path, own) {
			found = true
		} else {
			t.Errorf("%s writes to the table of trees", path)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Error("the test does not find the writes of Trees itself, so it proves nothing")
	}
}

func TestWritesToTreesAreRecognised(t *testing.T) {
	for code, want := range map[string]bool{
		`"INSERT INTO nothlir.trees (id)"`:                 true,
		"`UPDATE\n\tnothlir.trees SET name = $1`":          true,
		`"delete from only trees"`:                         true,
		`"TRUNCATE nothlir.trees"`:                         true,
		`UPDATE "nothlir"."trees" SET name = $1`:           true,
		`pgx.Identifier{"nothlir", "trees"}`:               true,
		`"SELECT id FROM nothlir.trees FOR UPDATE"`:        false,
		`"INSERT INTO nothlir.changes (tree) VALUES ($1)"`: false,
		`"UPDATE nothlir.trees_seen SET seen = true"`:      false,
	} {
		if got := writesToTrees.MatchString(code); got != want {
			t.Errorf("%s: writes = %v, want %v", code, got, want)
		}
	}
}
