package main

import (
	"fmt"
	"io"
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

func (r *repository) next(out io.Writer) {
	found := false
	for _, id := range sorted(r.tasks) {
		if task := r.tasks[id]; task.status() == "todo" && len(r.waitingFor(task)) == 0 {
			fmt.Fprintf(out, "%s  %s\n", id, task.title())
			found = true
		}
	}
	if !found {
		fmt.Fprintln(out, "No task can start now.")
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

// context joins a task with the goal of its epic, its requirements and its decisions.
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
		for _, id := range ids {
			req := r.requirements[id]
			if req == nil {
				return "", fmt.Errorf("requirement %s does not exist", id)
			}
			fmt.Fprintf(&out, "\n%s\nFrom %s\n", strings.TrimSpace(req.text), req.path)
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
