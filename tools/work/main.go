// Command work checks and queries the spec, decisions and work files of the repository.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const usage = `usage: go -C tools/work run . <command>

  check          report broken links, IDs, fields and statuses
  next           list tasks that can start now, and show which are taken
  context <id>   print a task with its requirements, their domain terms and its decisions
  board          show progress by milestone and epic
`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New(usage)
	}
	root, err := findRoot()
	if err != nil {
		return err
	}
	repo, err := load(root)
	if err != nil {
		return err
	}
	switch {
	case args[0] == "check" && len(args) == 1:
		problems, warnings := repo.check()
		for _, w := range warnings {
			fmt.Fprintln(out, "warning:", w)
		}
		for _, p := range problems {
			fmt.Fprintln(out, "error:", p)
		}
		if len(problems) > 0 {
			return fmt.Errorf("%d problem(s) found", len(problems))
		}
		fmt.Fprintf(out, "ok: %d requirements, %d decisions, %d milestones, %d epics, %d tasks\n",
			len(repo.requirements), len(repo.decisions), len(repo.milestones), len(repo.epics), len(repo.tasks))
		return nil
	case args[0] == "next" && len(args) == 1:
		branches, err := originBranches(root)
		repo.next(out, branches, err)
		return nil
	case args[0] == "board" && len(args) == 1:
		repo.board(out)
		return nil
	case args[0] == "context" && len(args) == 2:
		text, err := repo.context(args[1])
		if err != nil {
			return err
		}
		_, err = io.WriteString(out, text)
		return err
	}
	return errors.New(usage)
}

// findRoot walks up from the working directory to the repository root.
func findRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if info, err := os.Stat(filepath.Join(dir, "work", "tasks")); err == nil && info.IsDir() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("repository root not found: no work/tasks directory above the working directory")
		}
		dir = parent
	}
}
