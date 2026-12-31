package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// git runs Git in a folder, without the settings of the user.
func git(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir, "-c", "user.name=Test", "-c", "user.email=test@example.com"}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %q: %v\n%s", args, err, out)
	}
}

// nextWithOrigin runs next in a repository whose origin is a temporary folder with the given branches.
func nextWithOrigin(t *testing.T, branches ...string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	origin := t.TempDir()
	git(t, origin, "init", "-q")
	git(t, origin, "commit", "-q", "--allow-empty", "-m", "Start")
	for _, branch := range branches {
		git(t, origin, "branch", branch)
	}
	files := valid()
	files["work/tasks/T0004-fines.md"] = task("T0004", "todo", "[]", "[]")
	repo := build(t, files)
	git(t, repo.root, "init", "-q")
	git(t, repo.root, "remote", "add", "origin", origin)
	return nextOutput(repo)
}

func nextOutput(repo *repository) string {
	var out strings.Builder
	names, err := originBranches(repo.root)
	repo.next(&out, names, err)
	return out.String()
}

func TestNextMarksTakenTasks(t *testing.T) {
	for name, test := range map[string]struct {
		branches []string
		want     string
	}{
		"no branch":     {nil, "T0002  Do T0002\nT0004  Do T0004\n"},
		"one branch":    {[]string{"t0002-expiry"}, "T0002  Do T0002 (taken: t0002-expiry)\nT0004  Do T0004\n"},
		"two branches":  {[]string{"t0002-expiry", "t0002-other"}, "T0002  Do T0002 (taken: t0002-expiry, t0002-other)\nT0004  Do T0004\n"},
		"upper case":    {[]string{"T0002-expiry"}, "T0002  Do T0002 (taken: T0002-expiry)\nT0004  Do T0004\n"},
		"longer number": {[]string{"t00021-other"}, "T0002  Do T0002\nT0004  Do T0004\n"},
		"no hyphen":     {[]string{"t0002"}, "T0002  Do T0002\nT0004  Do T0004\n"},
		"in a folder":   {[]string{"old/t0002-expiry"}, "T0002  Do T0002\nT0004  Do T0004\n"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := nextWithOrigin(t, test.branches...); got != test.want {
				t.Fatalf("want %q, got %q", test.want, got)
			}
		})
	}
}

func TestNextListsTasksWhenOriginCannotBeRead(t *testing.T) {
	repo := build(t, valid())
	git(t, repo.root, "init", "-q")
	git(t, repo.root, "remote", "add", "origin", filepath.Join(t.TempDir(), "missing"))
	got := nextOutput(repo)
	if !strings.HasPrefix(got, "T0002  Do T0002\n") || !strings.Contains(got, "It is not known which tasks are taken") {
		t.Fatalf("got %q", got)
	}
}
