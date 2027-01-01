package genealogy

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// FirstPerson is the person around whom a tree opens (KIN-026).
type FirstPerson struct {
	Person shared.ID
	// Version grows with each choice (MAP-009).
	Version int64
}

// FirstPerson returns the person who is shown first. Until the user chooses one, it is the person who was added first. It is
// nil in an empty tree. FirstPerson returns ErrNotFound if the user may not read the tree.
func (s *Service) FirstPerson(ctx context.Context, user, tree shared.ID) (*FirstPerson, error) {
	if err := found(s.access.MayRead(ctx, user, tree)); err != nil {
		return nil, err
	}
	return s.store.FirstPerson(ctx, tree)
}

// ChooseFirstPerson makes a person of the tree the one who is shown first. The version is the one that the user saw. If it is
// not the current one, nothing is saved, and ChooseFirstPerson returns the current first person with ErrChanged. The same
// person again is not a change, so it is not recorded. ChooseFirstPerson returns ErrNotFound if the person is not in the tree,
// or if the user may not change it.
func (s *Service) ChooseFirstPerson(ctx context.Context, user, tree shared.ID, version int64, person shared.ID) (FirstPerson, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return FirstPerson{}, err
	}
	var first FirstPerson
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		current, err := s.store.FirstPersonForChange(ctx, tree)
		if err != nil {
			return err
		}
		// An empty tree does not have this person either.
		if current == nil {
			return ErrNotFound
		}
		first = *current
		if first.Version != version {
			return ErrChanged
		}
		if _, err := s.store.Person(ctx, tree, person); err != nil {
			return err
		}
		if first.Person == person {
			return nil
		}
		before := first
		first = FirstPerson{Person: person, Version: before.Version + 1}
		if err := s.store.SaveFirstPerson(ctx, tree, first); err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandChooseFirstPerson, Subject: tree, FirstPersonBefore: &before})
	})
	if err != nil && !errors.Is(err, ErrChanged) {
		return FirstPerson{}, err
	}
	return first, err
}
