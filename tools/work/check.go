package main

import (
	"fmt"
	"maps"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

const maxContextLines = 300

var (
	workStatuses     = []string{"todo", "done", "dropped"}
	decisionStatuses = []string{"proposed", "accepted", "superseded"}
	markdownLink     = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	inlineCode       = regexp.MustCompile("`[^`]*`")
	requirementID    = regexp.MustCompile(`\b([A-Z]{2,6})-\d{3}\b`)
	testEndings      = []string{"_test.go", ".test.ts", ".test.tsx", ".spec.ts"}
)

func sorted[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

func (r *repository) check() (problems, warnings []string) {
	r.checkItems(r.milestones, workStatuses, []string{"id", "title", "status"}, []string{"Goal", "Done when"})
	r.checkItems(r.epics, workStatuses, []string{"id", "title", "milestone", "status"}, []string{"Goal", "Done when"})
	r.checkItems(r.tasks, workStatuses, []string{"id", "title", "epic", "status", "depends", "spec", "decisions"},
		[]string{"Goal", "Scope", "Acceptance criteria", "Verify"})
	r.checkItems(r.decisions, decisionStatuses, []string{"id", "title", "status"}, []string{"Context", "Decision"})

	for _, id := range sorted(r.epics) {
		r.checkParent(r.epics[id], "milestone", r.milestones)
	}
	for _, id := range sorted(r.tasks) {
		task := r.tasks[id]
		r.checkParent(task, "epic", r.epics)
		r.checkTask(task)
		if task.status() == "todo" {
			if text, err := r.context(id); err == nil && strings.Count(text, "\n") > maxContextLines {
				warnings = append(warnings, fmt.Sprintf("%s: its context has %d lines, over %d; consider splitting it",
					task.path, strings.Count(text, "\n"), maxContextLines))
			}
		}
	}
	r.checkCycles()
	r.checkTests()
	if err := r.walkMarkdown(".", r.checkLinks); err != nil {
		r.problem("%v", err)
	}
	return r.problems, warnings
}

func (r *repository) checkItems(items map[string]*item, statuses, fields, sections []string) {
	for _, id := range sorted(items) {
		it := items[id]
		for _, name := range fields {
			if it.fields[name] == "" {
				r.problem("%s: field %q is missing or empty; write [] for an empty list", it.path, name)
			}
		}
		for _, name := range sorted(it.fields) {
			if !slices.Contains(fields, name) {
				r.problem("%s: unknown field %q", it.path, name)
			}
		}
		if it.status() != "" && !slices.Contains(statuses, it.status()) {
			r.problem("%s: status %q must be one of %s", it.path, it.status(), strings.Join(statuses, ", "))
		}
		for _, name := range sections {
			text := strings.TrimSpace(section(it.body, name))
			if text == "" {
				r.problem("%s: section %q is missing or empty", it.path, name)
			}
			if name != "Acceptance criteria" && name != "Done when" {
				continue
			}
			open, ticked := strings.Contains(text, "- [ ]"), strings.Contains(strings.ToLower(text), "- [x]")
			if text != "" && !open && !ticked {
				r.problem("%s: section %q needs at least one \"- [ ]\" line", it.path, name)
			}
			if open && it.status() == "done" {
				r.problem("%s: status is done, but %q has open items", it.path, name)
			}
		}
	}
}

// checkParent checks that the parent exists and is not closed while the child is open.
func (r *repository) checkParent(it *item, field string, parents map[string]*item) {
	id := it.fields[field]
	if id == "" {
		return
	}
	parent := parents[id]
	if parent == nil {
		r.problem("%s: %s %s does not exist", it.path, field, id)
	} else if it.status() == "todo" && parent.status() != "todo" {
		r.problem("%s: is todo, but its %s %s is %s", it.path, field, id, parent.status())
	}
}

func (r *repository) checkTask(task *item) {
	for _, name := range []string{"depends", "spec", "decisions"} {
		value := task.fields[name]
		if value != "" && !(strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]")) {
			r.problem("%s: field %q must be a list such as [a, b]", task.path, name)
		}
	}
	for _, id := range task.list("depends") {
		other := r.tasks[id]
		switch {
		case other == nil:
			r.problem("%s: depends on %s, which does not exist", task.path, id)
		case task.status() == "todo" && other.status() == "dropped":
			r.problem("%s: depends on %s, which was dropped", task.path, id)
		case task.status() == "done" && other.status() != "done":
			r.problem("%s: is done, but depends on %s, which is %s", task.path, id, other.status())
		}
	}
	for _, id := range task.list("spec") {
		if req := r.requirements[id]; req == nil {
			r.problem("%s: requirement %s does not exist", task.path, id)
		} else if req.retired && task.status() == "todo" {
			r.problem("%s: requirement %s is retired", task.path, id)
		}
	}
	if task.status() == "todo" {
		for _, id := range r.requirementIDs(task.title() + "\n" + task.body) {
			if !slices.Contains(task.list("spec"), id) {
				r.problem("%s: names %s, which is not in its spec", task.path, id)
			}
		}
	}
	for _, id := range task.list("decisions") {
		if decision := r.decisions[id]; decision == nil {
			r.problem("%s: decision %s does not exist", task.path, id)
		} else if decision.status() == "superseded" && task.status() == "todo" {
			r.problem("%s: decision %s is superseded", task.path, id)
		}
	}
}

// requirementIDs returns each requirement ID in the text once. The spec must use the prefix, so SHA-256 is not an ID.
func (r *repository) requirementIDs(text string) []string {
	var out []string
	for _, match := range requirementID.FindAllStringSubmatch(text, -1) {
		if _, known := r.prefixes[match[1]]; known && !slices.Contains(out, match[0]) {
			out = append(out, match[0])
		}
	}
	return out
}

// checkTests checks that a test names each requirement of the done tasks. It can't tell if the test is good.
func (r *repository) checkTests() {
	tested := map[string]bool{}
	err := r.walk(".", testEndings, func(path, text string) {
		// The tests of this tool use IDs only as examples.
		if strings.HasPrefix(path, "tools/work/") {
			return
		}
		for _, id := range r.requirementIDs(text) {
			tested[id] = true
		}
	})
	if err != nil {
		r.problem("%v", err)
		return
	}
	for _, id := range sorted(r.tasks) {
		task := r.tasks[id]
		if task.status() != "done" {
			continue
		}
		for _, id := range task.list("spec") {
			if req := r.requirements[id]; req != nil && !req.retired && !tested[id] {
				r.problem("%s: is done, but no test names %s", task.path, id)
			}
		}
	}
}

func (r *repository) checkCycles() {
	const visiting, visited = 1, 2
	state := map[string]int{}
	var visit func(id string, trail []string)
	visit = func(id string, trail []string) {
		trail = append(trail, id)
		if state[id] == visiting {
			r.problem("tasks depend on each other in a circle: %s", strings.Join(trail[slices.Index(trail, id):], " -> "))
			return
		}
		if state[id] == visited || r.tasks[id] == nil {
			return
		}
		state[id] = visiting
		for _, next := range r.tasks[id].list("depends") {
			visit(next, trail)
		}
		state[id] = visited
	}
	for _, id := range sorted(r.tasks) {
		visit(id, nil)
	}
}

// checkLinks checks that relative links in a Markdown file point to something that exists.
func (r *repository) checkLinks(path, text string) {
	eachLine(text, func(line string, fenced bool) {
		if fenced {
			return
		}
		for _, match := range markdownLink.FindAllStringSubmatch(inlineCode.ReplaceAllString(line, ""), -1) {
			target, err := url.Parse(match[1])
			if err != nil || target.Scheme != "" || target.Host != "" || target.Path == "" {
				continue
			}
			full := filepath.Join(r.root, filepath.Dir(path), target.Path)
			if strings.HasPrefix(target.Path, "/") {
				full = filepath.Join(r.root, target.Path)
			}
			if _, err := os.Stat(full); err != nil {
				r.problem("%s: broken link to %s", path, match[1])
			}
		}
	})
}

// section returns the text below a level 2 heading, up to the next one.
func section(body, name string) string {
	var out strings.Builder
	inside := false
	eachLine(body, func(line string, fenced bool) {
		if !fenced && strings.HasPrefix(line, "## ") {
			inside = strings.TrimSpace(line[3:]) == name
			return
		}
		if inside {
			out.WriteString(line + "\n")
		}
	})
	return out.String()
}
