package genealogy

import (
	"context"
	"errors"
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// The reasons to refuse a link to a parent.
var (
	ErrParentageKindUnknown = errors.New("the kind of the parentage is unknown")
	ErrParentageExists      = errors.New("the two people already have a parentage of this kind")
	ErrOwnParent            = errors.New("nobody can be their own parent")
	ErrOwnAncestor          = errors.New("the link would make a person their own ancestor")
	ErrThirdBirthParent     = errors.New("the child already has two birth parents")
	ErrThirdGeneticParent   = errors.New("the child already has two genetic parents")
	ErrSecondBirthMother    = errors.New("the child already has a birth mother")
	ErrSecondBirthFather    = errors.New("the child already has a birth father")
)

// ParentageKind says how a parent is linked to a child (ONT-020).
type ParentageKind string

// The kinds of a parentage. Birth is what the records say, and genetic means that it was proved.
const (
	BirthParent    ParentageKind = "birth"
	GeneticParent  ParentageKind = "genetic"
	AdoptiveParent ParentageKind = "adoptive"
	FosterParent   ParentageKind = "foster"
	StepParent     ParentageKind = "step"
	Guardian       ParentageKind = "guardian"
	OtherParent    ParentageKind = "other"
)

// AncestorKinds are the kinds of links that lead to an ancestor. Only they must not make a circle (ONT-022).
var AncestorKinds = []ParentageKind{BirthParent, GeneticParent}

// maxParents is how many parents of one kind a child can have. The other kinds have no limit (ONT-021).
const maxParents = 2

// Parentage is a claim that one person is a parent of another one.
type Parentage struct {
	ID     shared.ID
	Status Status
	// Version grows with each change (MAP-009).
	Version int64
	Kind    ParentageKind
	Child   shared.ID
	Parent  shared.ID
}

// Parent is a parentage together with the sex of the parent. The sex is nil when it is unknown.
type Parent struct {
	Parentage
	Sex *Sex
}

// NewParentageValues is what the user says about a new parent of a child.
type NewParentageValues struct {
	Parent shared.ID
	Kind   string
}

// newParentage makes an open claim, or says why it can't.
func newParentage(child shared.ID, values NewParentageValues) (Parentage, error) {
	parentage := Parentage{ID: shared.NewID(), Status: Open, Version: 1, Kind: ParentageKind(values.Kind), Child: child, Parent: values.Parent}
	switch parentage.Kind {
	case BirthParent, GeneticParent, AdoptiveParent, FosterParent, StepParent, Guardian, OtherParent:
	default:
		return Parentage{}, ErrParentageKindUnknown
	}
	if parentage.Child == parentage.Parent {
		return Parentage{}, ErrOwnParent
	}
	return parentage, nil
}

// fits says why the child can't have this parent next to the other ones, or returns nil (ONT-021).
func (p Parent) fits(others []Parent) error {
	sameKind := 0
	var sameSex bool
	for _, other := range others {
		if other.Kind != p.Kind {
			continue
		}
		if other.Parent == p.Parent {
			return ErrParentageExists
		}
		sameKind++
		sameSex = sameSex || p.Sex != nil && other.Sex != nil && p.Sex.Value == other.Sex.Value
	}
	switch {
	case p.Kind == BirthParent && sameKind >= maxParents:
		return ErrThirdBirthParent
	case p.Kind == GeneticParent && sameKind >= maxParents:
		return ErrThirdGeneticParent
	// An unknown or other sex is never a second mother or father.
	case p.Kind == BirthParent && sameSex && p.Sex.Value == Female:
		return ErrSecondBirthMother
	case p.Kind == BirthParent && sameSex && p.Sex.Value == Male:
		return ErrSecondBirthFather
	}
	return nil
}

// AddParentage links two people of the tree as child and parent. It returns ErrNotFound if one of them is not in the tree,
// or if the user may not change it, also when the values are wrong.
func (s *Service) AddParentage(ctx context.Context, user, tree, child shared.ID, values NewParentageValues) (Parentage, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Parentage{}, err
	}
	var parentage Parentage
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// This lock is always the first one. In another order, two changes could wait for each other for ever.
		if err := s.store.LockLinks(ctx, tree); err != nil {
			return err
		}
		if _, err := s.store.PersonForChange(ctx, tree, child); err != nil {
			return err
		}
		parent, err := s.store.Person(ctx, tree, values.Parent)
		if err != nil {
			return err
		}
		if parentage, err = newParentage(child, values); err != nil {
			return err
		}
		if err := s.checkParent(ctx, tree, Parent{Parentage: parentage, Sex: parent.Sex}); err != nil {
			return err
		}
		if err := s.store.AddParentage(ctx, tree, parentage); err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandAddParentage, Subject: parentage.ID, Person: child})
	})
	if err != nil {
		return Parentage{}, err
	}
	return parentage, nil
}

// checkParent compares the parent with everything in the tree that it could disagree with. The links must be locked.
func (s *Service) checkParent(ctx context.Context, tree shared.ID, parent Parent) error {
	others, err := s.store.Parents(ctx, tree, parent.Child)
	if err != nil {
		return err
	}
	if err := parent.fits(others); err != nil {
		return err
	}
	if !slices.Contains(AncestorKinds, parent.Kind) {
		return nil
	}
	circle, err := s.store.IsAncestor(ctx, tree, parent.Child, parent.Parent)
	if err != nil {
		return err
	}
	if circle {
		return ErrOwnAncestor
	}
	return nil
}
