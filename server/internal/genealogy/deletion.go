package genealogy

import (
	"context"
	"errors"
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Links are all links of one person. They are lost when the person is deleted (GEN-017).
type Links struct {
	// People is everyone at the other end of a link, each one once. The person is not here.
	People     []ListedPerson
	Parentages []Parentage
	// Unions are in the order in which they were added.
	Unions []Union
}

// are says if these are exactly the links with these IDs. The order of the IDs says nothing.
func (l Links) are(seen []shared.ID) bool {
	isSeen := make(map[shared.ID]bool, len(seen))
	for _, id := range seen {
		isSeen[id] = true
	}
	for _, link := range l.Parentages {
		if !isSeen[link.ID] {
			return false
		}
	}
	for _, union := range l.Unions {
		if !isSeen[union.ID] {
			return false
		}
	}
	return len(isSeen) == len(l.Parentages)+len(l.Unions)
}

// Links returns what a deletion of the person would cost. Brothers and sisters are not links. Links returns ErrNotFound if
// the person is not in the tree, and also if the user may not read the tree.
func (s *Service) Links(ctx context.Context, user, tree, person shared.ID) (Links, error) {
	around, err := s.Around(ctx, user, tree, person, 1)
	if err != nil {
		return Links{}, err
	}
	var links Links
	// The first one is the person.
	for _, other := range around.People[1:] {
		links.People = append(links.People, other.ListedPerson)
	}
	// The people around can also have links with each other.
	for _, link := range around.Parentages {
		if link.Child == person || link.Parent == person {
			links.Parentages = append(links.Parentages, link)
		}
	}
	for _, union := range around.Unions {
		if slices.Contains(union.Partners[:], person) {
			links.Unions = append(links.Unions, union)
		}
	}
	return links, nil
}

// Delete deletes a person with all their links, and nobody else (GEN-017). Seen has the IDs of all links that the user saw
// before. If the person has other links now, nothing is saved, and Delete returns the current ones with ErrChanged. If the
// tree opened around this person, it then opens around the one who was added first among the others (KIN-026). Delete
// returns ErrNotFound if the person is not in the tree, or if the user may not change it.
func (s *Service) Delete(ctx context.Context, user, tree, id shared.ID, seen []shared.ID) (Links, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Links{}, err
	}
	var links Links
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// The order of the locks is the same as in AddParentage. No link can appear after this.
		if err := s.store.LockLinks(ctx, tree); err != nil {
			return err
		}
		person, err := s.store.PersonForDeletion(ctx, tree, id)
		if err != nil {
			return err
		}
		if links, err = s.Links(ctx, user, tree, id); err != nil {
			return err
		}
		if !links.are(seen) {
			return ErrChanged
		}
		if err := s.store.DeletePerson(ctx, tree, id); err != nil {
			return err
		}
		firstBefore, err := s.replaceFirstPerson(ctx, tree, id)
		if err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{
			Tree: tree, User: user, Command: commandDeletePerson, Subject: id, Person: id,
			PersonBefore: &person, LinksBefore: &links, FirstPersonBefore: firstBefore,
		})
	})
	if err != nil && !errors.Is(err, ErrChanged) {
		return Links{}, err
	}
	return links, err
}

// replaceFirstPerson gives the tree another first person if it was the deleted one, and returns the choice before. It returns
// nil if the tree opens around someone else. With nobody left, the tree has no first person.
func (s *Service) replaceFirstPerson(ctx context.Context, tree, deleted shared.ID) (*FirstPerson, error) {
	before, err := s.store.FirstPersonForChange(ctx, tree)
	if err != nil || before == nil || before.Person != deleted {
		return nil, err
	}
	next, err := s.store.AddedFirst(ctx, tree)
	if errors.Is(err, ErrNotFound) {
		return before, s.store.ForgetFirstPerson(ctx, tree)
	}
	if err != nil {
		return nil, err
	}
	return before, s.store.SaveFirstPerson(ctx, tree, FirstPerson{Person: next, Version: before.Version + 1})
}
