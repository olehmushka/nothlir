package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

// originBranches returns the names of the branches that origin has now. It does not need an earlier fetch.
func originBranches(root string) ([]string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", "-C", root, "ls-remote", "--heads", "origin")
	// Git must fail, not wait for a password that nobody types.
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, errors.New("git ls-remote took too long")
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			if reason, _, _ := strings.Cut(strings.TrimSpace(string(exit.Stderr)), "\n"); reason != "" {
				return nil, errors.New(reason)
			}
		}
		return nil, fmt.Errorf("git ls-remote: %w", err)
	}
	var branches []string
	for _, line := range strings.Split(string(out), "\n") {
		if _, name, ok := strings.Cut(strings.TrimSpace(line), "\trefs/heads/"); ok {
			branches = append(branches, name)
		}
	}
	return branches, nil
}

// branchesOf returns the branches that belong to a task: the ones that start with its ID and a hyphen.
func branchesOf(id string, branches []string) []string {
	var out []string
	for _, branch := range branches {
		if strings.HasPrefix(strings.ToLower(branch), strings.ToLower(id)+"-") {
			out = append(out, branch)
		}
	}
	return out
}
