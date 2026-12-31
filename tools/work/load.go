package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// item is a milestone, epic, task or decision file.
type item struct {
	id, path string
	fields   map[string]string
	body     string
}

func (i *item) list(name string) []string {
	value := strings.TrimSuffix(strings.TrimPrefix(i.fields[name], "["), "]")
	var out []string
	for _, part := range strings.Split(value, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}

func (i *item) title() string  { return i.fields["title"] }
func (i *item) status() string { return i.fields["status"] }

// requirement is a level 3 heading with an ID in the spec, and the text below it.
type requirement struct {
	id, path, text string
	retired        bool
}

type repository struct {
	root         string
	milestones   map[string]*item
	epics        map[string]*item
	tasks        map[string]*item
	decisions    map[string]*item
	requirements map[string]*requirement
	specs        map[string]string // path of a spec file to its text
	prefixes     map[string]string // requirement prefix to the file that owns it
	problems     []string          // found while loading
}

func (r *repository) problem(format string, args ...any) {
	r.problems = append(r.problems, fmt.Sprintf(format, args...))
}

func load(root string) (*repository, error) {
	r := &repository{root: root, requirements: map[string]*requirement{}, specs: map[string]string{}, prefixes: map[string]string{}}
	for _, kind := range []struct {
		dir    string
		digits int
		letter string
		into   *map[string]*item
	}{
		{"work/milestones", 2, "M", &r.milestones},
		{"work/epics", 3, "E", &r.epics},
		{"work/tasks", 4, "T", &r.tasks},
		{"docs/decisions", 4, "D", &r.decisions},
	} {
		name := regexp.MustCompile(fmt.Sprintf(`^(%s\d{%d})-[a-z0-9-]+\.md$`, kind.letter, kind.digits))
		items, err := r.loadItems(kind.dir, name)
		if err != nil {
			return nil, err
		}
		*kind.into = items
	}
	return r, r.loadSpec()
}

func (r *repository) loadItems(dir string, name *regexp.Regexp) (map[string]*item, error) {
	items := map[string]*item{}
	entries, err := os.ReadDir(filepath.Join(r.root, dir))
	if errors.Is(err, fs.ErrNotExist) {
		return items, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".md" {
			continue
		}
		path := dir + "/" + entry.Name()
		match := name.FindStringSubmatch(entry.Name())
		if match == nil {
			r.problem("%s: file name must match %s", path, name)
			continue
		}
		text, err := readText(filepath.Join(r.root, path))
		if err != nil {
			return nil, err
		}
		it := &item{id: match[1], path: path}
		if it.fields, it.body, err = parseFields(text); err != nil {
			r.problem("%s: %v", path, err)
			continue
		}
		if it.fields["id"] != it.id {
			r.problem("%s: id is %q, but the file name says %s", path, it.fields["id"], it.id)
		}
		if other := items[it.id]; other != nil {
			r.problem("%s: %s is already used by %s", path, it.id, other.path)
			continue
		}
		items[it.id] = it
	}
	return items, nil
}

// parseFields splits a file into its "name: value" fields and the text after them.
func parseFields(text string) (map[string]string, string, error) {
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return nil, "", errors.New("must start with fields between --- lines")
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", errors.New("the fields have no closing --- line")
	}
	fields := map[string]string{}
	for _, line := range strings.Split(head, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		name, value, ok := strings.Cut(line, ":")
		if !ok || name != strings.TrimSpace(name) {
			return nil, "", fmt.Errorf("field %q must be \"name: value\" on one line", line)
		}
		if _, exists := fields[name]; exists {
			return nil, "", fmt.Errorf("field %q appears twice", name)
		}
		fields[name] = strings.TrimSpace(value)
	}
	return fields, strings.TrimSpace(body) + "\n", nil
}

var (
	requirementHeading = regexp.MustCompile(`^### (([A-Z]{2,6})-\d{3}): (.+)$`)
	almostRequirement  = regexp.MustCompile(`^#+ *[A-Za-z]+-\d+\b`)
	sectionHeading     = regexp.MustCompile(`^#{1,3} `)
)

func (r *repository) loadSpec() error {
	return r.walkMarkdown("spec", func(path, text string) {
		r.specs[path] = text
		var current *requirement
		eachLine(text, func(line string, fenced bool) {
			if !fenced && sectionHeading.MatchString(line) {
				current = nil
			}
			match := requirementHeading.FindStringSubmatch(line)
			switch {
			case fenced:
			case match != nil:
				current = &requirement{id: match[1], path: path, retired: strings.HasSuffix(match[3], "(retired)")}
				if other := r.requirements[current.id]; other != nil {
					r.problem("%s: %s is already defined in %s", path, current.id, other.path)
				} else {
					r.requirements[current.id] = current
				}
				if owner, ok := r.prefixes[match[2]]; ok && owner != path {
					r.problem("%s: prefix %s belongs to %s", path, match[2], owner)
				} else {
					r.prefixes[match[2]] = path
				}
			case almostRequirement.MatchString(line):
				r.problem("%s: heading %q must look like \"### ABC-001: One rule\"", path, line)
			}
			if current != nil {
				current.text += line + "\n"
			}
		})
	})
}

// walkMarkdown calls visit for each Markdown file below dir, with a path relative to the root.
func (r *repository) walkMarkdown(dir string, visit func(path, text string)) error {
	return r.walk(dir, []string{".md"}, visit)
}

// walk calls visit for each file below dir with one of the endings. It skips folders with files that we did not write.
func (r *repository) walk(dir string, endings []string, visit func(path, text string)) error {
	start := filepath.Join(r.root, dir)
	if _, err := os.Stat(start); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return filepath.WalkDir(start, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() && path != start {
			switch name := entry.Name(); {
			case strings.HasPrefix(name, ".") && name != ".github",
				name == "target", name == "node_modules", name == "vendor", name == "build":
				return filepath.SkipDir
			}
		}
		hasEnding := func(ending string) bool { return strings.HasSuffix(path, ending) }
		if entry.IsDir() || !slices.ContainsFunc(endings, hasEnding) {
			return nil
		}
		text, err := readText(path)
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(r.root, path)
		if err != nil {
			return err
		}
		visit(filepath.ToSlash(relative), text)
		return nil
	})
}

// eachLine reports each line and whether it is part of a fenced code block.
func eachLine(text string, visit func(line string, fenced bool)) {
	fence := ""
	for _, line := range strings.Split(strings.TrimSuffix(text, "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence == "" && (strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~")):
			fence = trimmed[:3]
			visit(line, true)
		case fence != "" && strings.HasPrefix(trimmed, fence):
			fence = ""
			visit(line, true)
		default:
			visit(line, fence != "")
		}
	}
}

// readText reads a file with Windows line endings normalised.
func readText(path string) (string, error) {
	data, err := os.ReadFile(path)
	return strings.ReplaceAll(string(data), "\r\n", "\n"), err
}
