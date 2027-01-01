package genealogy_test

import (
	"context"
	"slices"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// graph is a store that has only links, and counts what is read.
type graph struct {
	*ports
	links       map[shared.ID][]genealogy.Parentage
	steps, read int
}

func newGraph() *graph {
	return &graph{ports: &ports{mayRead: true}, links: map[shared.ID][]genealogy.Parentage{}}
}

// link makes a link between two people, and returns the child.
func (g *graph) link(child, parent shared.ID) shared.ID {
	link := genealogy.Parentage{ID: shared.NewID(), Child: child, Parent: parent}
	g.links[child] = append(g.links[child], link)
	g.links[parent] = append(g.links[parent], link)
	return child
}

// line adds this many people, each one the child of the one before, and returns the last one.
func (g *graph) line(start shared.ID, count int) shared.ID {
	for range count {
		start = g.link(shared.NewID(), start)
	}
	return start
}

// crowd adds this many people below the person. Each of them has two children.
func (g *graph) crowd(top shared.ID, count int) {
	people := []shared.ID{top}
	for i := range count {
		people = append(people, g.link(shared.NewID(), people[i/2]))
	}
}

func (g *graph) LinksOf(_ context.Context, _ shared.ID, people []shared.ID) ([]genealogy.Parentage, []genealogy.Union, error) {
	g.steps++
	g.read += len(people)
	var links []genealogy.Parentage
	for _, person := range people {
		for _, link := range g.links[person] {
			if !slices.ContainsFunc(links, func(other genealogy.Parentage) bool { return other.ID == link.ID }) {
				links = append(links, link)
			}
		}
	}
	return links, nil, nil
}

func (g *graph) People(_ context.Context, _ shared.ID, ids []shared.ID) ([]genealogy.Person, error) {
	var people []genealogy.Person
	for _, id := range ids {
		people = append(people, genealogy.Person{ID: id})
	}
	return people, nil
}

// answers asks what happens to the paths without the person.
func (g *graph) answers(t *testing.T, person shared.ID, want genealogy.Paths) {
	t.Helper()
	g.steps, g.read = 0, 0
	paths, err := genealogy.NewService(g, g, g, g).Paths(t.Context(), shared.NewID(), shared.NewID(), person)
	if err != nil || paths != want {
		t.Errorf("paths = %q, %v after %d people, want %q", paths, err, g.read, want)
	}
}

// GEN-025
func TestGEN025PersonWithAtMostOneRelativeJoinsNobody(t *testing.T) {
	g, alone, parent := newGraph(), shared.NewID(), shared.NewID()
	g.answers(t, alone, genealogy.PathsKept)
	g.answers(t, g.link(shared.NewID(), parent), genealogy.PathsKept)
}

// GEN-025, MAP-007: the small part is found before the limit, also when it is long and the other part is very large.
func TestGEN025SmallPartIsFoundNextToAVeryLargeOne(t *testing.T) {
	g, chen, bob := newGraph(), shared.NewID(), shared.NewID()
	g.link(chen, bob)
	g.crowd(bob, 30_000)
	g.line(chen, 40)
	g.answers(t, chen, genealogy.PathsLost)
	if g.read > 5000 {
		t.Errorf("%d people were read to find a part of 40", g.read)
	}
}

// GEN-025: three relatives, and only two of them meet.
func TestGEN025OnePartIsEnoughToLoseAPath(t *testing.T) {
	g, chen, maya := newGraph(), shared.NewID(), shared.NewID()
	bob, alice := shared.NewID(), shared.NewID()
	g.link(chen, bob)
	g.link(chen, alice)
	g.link(maya, chen)
	ann := g.link(shared.NewID(), bob)
	g.link(ann, alice)
	g.answers(t, chen, genealogy.PathsLost)
	g.link(maya, ann)
	g.answers(t, chen, genealogy.PathsKept)
}

// GEN-025, MAP-007: a narrow tree must not need thousands of steps.
func TestMAP007SearchForPathsStopsAfterTheLimit(t *testing.T) {
	for name, grow := range map[string]func(*graph, shared.ID){
		"wide":   func(g *graph, top shared.ID) { g.crowd(top, 15_000) },
		"narrow": func(g *graph, top shared.ID) { g.line(top, 15_000) },
	} {
		t.Run(name, func(t *testing.T) {
			g, chen, bob := newGraph(), shared.NewID(), shared.NewID()
			g.link(chen, bob)
			grow(g, bob)
			grow(g, g.link(shared.NewID(), chen))
			g.answers(t, chen, genealogy.PathsNotKnown)
			// The first two steps and their people belong to the question about the links.
			if g.read > 10_010 || g.steps > 210 {
				t.Errorf("%d people in %d steps were read", g.read, g.steps)
			}
		})
	}
}
