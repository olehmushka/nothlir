package genealogy

import (
	"context"
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Paths says what a deletion of a person does to the paths between the others. Every parentage and every union is a path.
type Paths string

// The answers to the question if people lose their path to each other (GEN-025).
const (
	PathsKept Paths = "kept"
	PathsLost Paths = "lost"
	// PathsNotKnown means that the tree is too large to be sure.
	PathsNotKnown Paths = "not_known"
)

const (
	// pathLimit is how many people are read before the answer is PathsNotKnown (MAP-007).
	pathLimit = 10_000
	// turnSize is how many people one search reads in one step. A step also counts as at least this many people, because
	// a narrow tree would otherwise need thousands of steps.
	turnSize = 50
)

// Paths says if two relatives of the person can't reach each other any more when the person is deleted (GEN-025). It returns
// ErrNotFound if the person is not in the tree, and also if the user may not read the tree.
func (s *Service) Paths(ctx context.Context, user, tree, person shared.ID) (Paths, error) {
	links, err := s.Links(ctx, user, tree, person)
	if err != nil {
		return "", err
	}
	parts := newParts(links.People)
	for read := 0; ; {
		switch {
		case len(parts.searches) <= 1:
			return PathsKept, nil
		case parts.hasFinished():
			return PathsLost, nil
		case read >= pathLimit:
			return PathsNotKnown, nil
		}
		step := parts.nextStep(pathLimit - read)
		read += max(len(step), turnSize)
		parentages, unions, err := s.store.LinksOf(ctx, tree, step)
		if err != nil {
			return "", err
		}
		for _, link := range parentages {
			if link.Child != person && link.Parent != person {
				parts.join(link.Child, link.Parent)
			}
		}
		for _, union := range unions {
			if union.Partners[0] != person && union.Partners[1] != person {
				parts.join(union.Partners[0], union.Partners[1])
			}
		}
	}
}

// search is everyone who was found from one relative, or from several who have met.
type search struct {
	found []shared.ID
	// waiting are those of them whose links were not read yet.
	waiting []shared.ID
}

// parts are the searches that have not met yet.
type parts struct {
	searches []*search
	// of has the search of each person who was found.
	of map[shared.ID]*search
}

// newParts starts one search from each relative.
func newParts(relatives []ListedPerson) *parts {
	p := &parts{of: make(map[shared.ID]*search)}
	for _, relative := range relatives {
		started := &search{}
		p.searches = append(p.searches, started)
		p.add(started, relative.ID)
	}
	return p
}

func (p *parts) add(s *search, person shared.ID) {
	s.found, s.waiting = append(s.found, person), append(s.waiting, person)
	p.of[person] = s
}

// hasFinished says if a search has no one left to visit. It then never meets the others.
func (p *parts) hasFinished() bool {
	return slices.ContainsFunc(p.searches, func(s *search) bool { return len(s.waiting) == 0 })
}

// nextStep returns at most this many people, and every search has its turn. So a small part is found fast next to a large one.
func (p *parts) nextStep(limit int) []shared.ID {
	var step []shared.ID
	for _, search := range p.searches {
		count := min(turnSize, limit-len(step), len(search.waiting))
		step = append(step, search.waiting[:count]...)
		search.waiting = search.waiting[count:]
	}
	return step
}

// join adds a link. At least one of the two people was already found.
func (p *parts) join(one, other shared.ID) {
	a, b := p.of[one], p.of[other]
	switch {
	case a == b:
	case a == nil:
		p.add(b, one)
	case b == nil:
		p.add(a, other)
	default:
		p.meet(a, b)
	}
}

// meet puts the smaller search into the larger one, so that few people move.
func (p *parts) meet(a, b *search) {
	if len(a.found) < len(b.found) {
		a, b = b, a
	}
	for _, person := range b.found {
		p.of[person] = a
	}
	a.found, a.waiting = append(a.found, b.found...), append(a.waiting, b.waiting...)
	p.searches = slices.DeleteFunc(p.searches, func(s *search) bool { return s == b })
}
