package genealogy_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/olehmushka/nothlir/server/"

// allowedModules are the only packages from outside that the domain may import.
var allowedModules = []string{"github.com/google/uuid"}

// forbiddenStandard are the packages of Go for storage and network. The packages below them are forbidden too.
var forbiddenStandard = []string{"database", "embed", "io/fs", "net", "os", "path/filepath", "syscall"}

func isOrIsBelow(path, parent string) bool {
	return path == parent || strings.HasPrefix(path, parent+"/")
}

// mayImport says if the domain may import a package that is not ours.
func mayImport(path string) bool {
	list, wanted := forbiddenStandard, false
	if first, _, _ := strings.Cut(path, "/"); strings.Contains(first, ".") {
		list, wanted = allowedModules, true
	}
	for _, entry := range list {
		if isOrIsBelow(path, entry) {
			return wanted
		}
	}
	return !wanted
}

func TestDomainImportsNoStorageNetworkOrFx(t *testing.T) {
	const root = "../../"
	seen := map[string]bool{}
	var visit func(ours string)
	visit = func(ours string) {
		if seen[ours] {
			return
		}
		seen[ours] = true
		files, err := filepath.Glob(filepath.Join(root, ours, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("no files in %s: %v", ours, err)
		}
		for _, name := range files {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
			if err != nil {
				t.Fatal(err)
			}
			for _, spec := range file.Imports {
				path, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					t.Fatal(err)
				}
				switch next, isOurs := strings.CutPrefix(path, module); {
				case isOurs && next == "internal/shared":
					visit(next)
				case isOurs || !mayImport(path):
					t.Errorf("%s imports %s", name, path)
				}
			}
		}
	}
	visit("internal/genealogy")
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Errorf("the test looks in the wrong folder: %v", err)
	}
}

func TestDomainMayImport(t *testing.T) {
	for path, want := range map[string]bool{
		"context": true, "errors": true, "strings": true, "github.com/google/uuid": true,
		"database/sql": false, "net": false, "net/http": false, "os": false, "embed": false,
		"go.uber.org/fx": false, "github.com/jackc/pgx/v5": false, "github.com/oapi-codegen/runtime": false,
	} {
		if got := mayImport(path); got != want {
			t.Errorf("%s: may import = %v, want %v", path, got, want)
		}
	}
}
