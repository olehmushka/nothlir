package postgrestest_test

import (
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
)

func TestCreate(t *testing.T) {
	postgrestest.Create(t)
}

// The test starts TestCreate again in a new process, to see if it fails or is skipped.
func TestMissingServerFailsOnlyInCI(t *testing.T) {
	tests := []struct {
		name, ci, want string
		fails          bool
	}{
		{"in CI", "true", "--- FAIL: TestCreate", true},
		{"on a developer's computer", "", "--- SKIP: TestCreate", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestCreate$", "-test.v")
			cmd.Env = append(os.Environ(), "NOTHLIR_TEST_DATABASE_URL=", "CI="+tt.ci)
			output, err := cmd.CombinedOutput()
			if (err != nil) != tt.fails || !strings.Contains(string(output), tt.want) {
				t.Errorf("result = %v, want %q in the output: %s", err, tt.want, output)
			}
		})
	}
}
