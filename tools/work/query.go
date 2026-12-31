package main

import (
	"fmt"
	"io"
	"slices"
	"strings"
)

// waitingFor returns the dependencies of a task that are not done.
func (r *repository) waitingFor(task *item) []string {
	var out []string
	for _, id := range task.list("depends") {
		if other := r.tasks[id]; other == nil || other.status() != "done" {
			out = append(out, id)
		}
	}
	return out
}

// next lists the tasks that can start, and marks the ones that have a branch. The error says why the branches
// could not be read, if they could not.
func (r *repository) next(out io.Writer, branches []string, err error) {
	found := false
	for _, id := range sorted(r.tasks) {
		if task := r.tasks[id]; task.status() == "todo" && len(r.waitingFor(task)) == 0 {
			line := id + "  " + task.title()
			if taken := branchesOf(id, branches); len(taken) > 0 {
				line += " (taken: " + strings.Join(taken, ", ") + ")"
			}
			fmt.Fprintln(out, line)
			found = true
		}
	}
	if !found {
		fmt.Fprintln(out, "No task can start now.")
	}
	if err != nil {
		fmt.Fprintf(out, "It is not known which tasks are taken, because origin can't be read: %v\n", err)
	}
}

func (r *repository) board(out io.Writer) {
	if len(r.milestones) == 0 {
		fmt.Fprintln(out, "No milestones yet.")
	}
	for _, mid := range sorted(r.milestones) {
		milestone := r.milestones[mid]
		fmt.Fprintf(out, "%s  %s (%s)\n", mid, milestone.title(), milestone.status())
		for _, eid := range sorted(r.epics) {
			epic := r.epics[eid]
			if epic.fields["milestone"] != mid {
				continue
			}
			var open []string
			done, total := 0, 0
			for _, tid := range sorted(r.tasks) {
				task := r.tasks[tid]
				if task.fields["epic"] != eid || task.status() == "dropped" {
					continue
				}
				total++
				if task.status() == "done" {
					done++
					continue
				}
				line := fmt.Sprintf("    %s  %s", tid, task.title())
				if waiting := r.waitingFor(task); len(waiting) > 0 {
					line += " (after " + strings.Join(waiting, ", ") + ")"
				}
				open = append(open, line)
			}
			fmt.Fprintf(out, "  %s  %s (%s, %d of %d tasks done)\n", eid, epic.title(), epic.status(), done, total)
			for _, line := range open {
				fmt.Fprintln(out, line)
			}
		}
	}
}

// termSections are the sections of a spec file that define its domain terms. A bounded context has the first two,
// and the ontology has the last two.
var termSections = []string{"Model", "Commands and events", "Things", "Claims"}

// terms joins the sections with domain terms of the given spec files. It is empty when no file has any.
func (r *repository) terms(paths []string) string {
	var out strings.Builder
	for _, path := range paths {
		for _, name := range termSections {
			if text := strings.TrimSpace(section(r.specs[path], name)); text != "" {
				fmt.Fprintf(&out, "\n### %s\n\n%s\n\nFrom %s\n", name, text, path)
			}
		}
	}
	return out.String()
}

// context joins a task with the goal of its epic, its requirements, their domain terms and its decisions.
func (r *repository) context(id string) (string, error) {
	task := r.tasks[id]
	if task == nil {
		return "", fmt.Errorf("task %s does not exist", id)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "# %s: %s\n\nStatus: %s. File: %s\n", id, task.title(), task.status(), task.path)
	if waiting := r.waitingFor(task); len(waiting) > 0 {
		fmt.Fprintf(&out, "\nNOT READY: %s must be done first.\n", strings.Join(waiting, ", "))
	}
	fmt.Fprintf(&out, "\n%s", task.body)
	if epic := r.epics[task.fields["epic"]]; epic != nil {
		fmt.Fprintf(&out, "\n# Part of %s: %s\n\n%s\n", epic.id, epic.title(), strings.TrimSpace(section(epic.body, "Goal")))
	}
	if ids := task.list("spec"); len(ids) > 0 {
		out.WriteString("\n# Requirements\n")
		var paths []string
		for _, id := range ids {
			req := r.requirements[id]
			if req == nil {
				return "", fmt.Errorf("requirement %s does not exist", id)
			}
			fmt.Fprintf(&out, "\n%s\nFrom %s\n", strings.TrimSpace(req.text), req.path)
			if !slices.Contains(paths, req.path) {
				paths = append(paths, req.path)
			}
		}
		if terms := r.terms(paths); terms != "" {
			out.WriteString("\n# Domain terms\n" + terms)
		}
	}
	if ids := task.list("decisions"); len(ids) > 0 {
		out.WriteString("\n# Decisions\n")
		for _, id := range ids {
			decision := r.decisions[id]
			if decision == nil {
				return "", fmt.Errorf("decision %s does not exist", id)
			}
			fmt.Fprintf(&out, "\n### %s: %s (%s)\n\n%s\nFrom %s\n", id, decision.title(), decision.status(),
				strings.TrimSpace(section(decision.body, "Decision")), decision.path)
		}
	}
	return out.String(), nil
}
