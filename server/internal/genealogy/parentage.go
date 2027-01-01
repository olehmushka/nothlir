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

// breaksRule says if a link was refused because of the other links in the tree, and not because something failed.
func breaksRule(err error) bool {
	for _, rule := range []error{
		ErrParentageExists, ErrOwnAncestor, ErrThirdBirthParent, ErrThirdGeneticParent, ErrSecondBirthMother, ErrSecondBirthFather,
	} {
		if errors.Is(err, rule) {
			return true
		}
	}
	return false
}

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
	kind, err := newParentageKind(values.Kind)
	if err != nil {
		return Parentage{}, err
	}
	parentage := Parentage{ID: shared.NewID(), Status: Open, Version: 1, Kind: kind, Child: child, Parent: values.Parent}
	if parentage.Child == parentage.Parent {
		return Parentage{}, ErrOwnParent
	}
	return parentage, nil
}

func newParentageKind(value string) (ParentageKind, error) {
	switch kind := ParentageKind(value); kind {
	case BirthParent, GeneticParent, AdoptiveParent, FosterParent, StepParent, Guardian, OtherParent:
		return kind, nil
	}
	return "", ErrParentageKindUnknown
}

// change returns the parentage with another kind and the next version. If the kind is the same, the version is too.
func (p Parentage) change(value string) (Parentage, error) {
	kind, err := newParentageKind(value)
	if err != nil {
		return Parentage{}, err
	}
	if kind != p.Kind {
		p.Kind = kind
		p.Version++
	}
	return p, nil
}

// secondBirthParent says why two birth parents of one child can't have these sexes, or returns nil (ONT-021). An unknown
// or other sex is never a second mother or father.
func secondBirthParent(one, other *Sex) error {
	if one == nil || other == nil || one.Value != other.Value {
		return nil
	}
	switch one.Value {
	case Female:
		return ErrSecondBirthMother
	case Male:
		return ErrSecondBirthFather
	}
	return nil
}

// fits says why the child can't have this parent next to the other ones, or returns nil (ONT-021). The others can hold
// this parentage as it was before a change.
func (p Parent) fits(others []Parent) error {
	sameKind := 0
	var sameSex error
	for _, other := range others {
		if other.ID == p.ID || other.Kind != p.Kind {
			continue
		}
		if other.Parent == p.Parent {
			return ErrParentageExists
		}
		sameKind++
		if sameSex == nil {
			sameSex = secondBirthParent(p.Sex, other.Sex)
		}
	}
	switch {
	case p.Kind == BirthParent && sameKind >= maxParents:
		return ErrThirdBirthParent
	case p.Kind == GeneticParent && sameKind >= maxParents:
		return ErrThirdGeneticParent
	case p.Kind == BirthParent:
		return sameSex
	}
	return nil
}

// AddParentage links two people of the tree as child and parent. It returns ErrNotFound if one of them is not in the tree,
// or if the user may not change it, also when the values are wrong. A second birth parent also makes a union of the two
// parents (GEN-012).
func (s *Service) AddParentage(ctx context.Context, user, tree, child shared.ID, values NewParentageValues) (Parentage, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Parentage{}, err
	}
	var parentage Parentage
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// This lock is always the first one. In another order, two changes could wait for each other for ever.
		err := s.store.LockLinks(ctx, tree)
		if err != nil {
			return err
		}
		parentage, err = s.linkParent(ctx, user, tree, child, values)
		return err
	})
	if err != nil {
		return Parentage{}, err
	}
	return parentage, nil
}

// linkParent is AddParentage inside a transaction that has locked the links.
func (s *Service) linkParent(ctx context.Context, user, tree, child shared.ID, values NewParentageValues) (Parentage, error) {
	if _, err := s.store.PersonForChange(ctx, tree, child); err != nil {
		return Parentage{}, err
	}
	parent, err := s.store.Person(ctx, tree, values.Parent)
	if err != nil {
		return Parentage{}, err
	}
	parentage, err := newParentage(child, values)
	if err != nil {
		return Parentage{}, err
	}
	others, err := s.store.Parents(ctx, tree, child)
	if err != nil {
		return Parentage{}, err
	}
	if err := s.checkParent(ctx, tree, Parent{Parentage: parentage, Sex: parent.Sex}, others, nil); err != nil {
		return Parentage{}, err
	}
	if err := s.store.AddParentage(ctx, tree, parentage); err != nil {
		return Parentage{}, err
	}
	err = s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandAddParentage, Subject: parentage.ID, Person: child})
	if err != nil {
		return Parentage{}, err
	}
	return parentage, s.uniteBirthParents(ctx, user, tree, parentage, others)
}

// ChangeParentage changes the kind of a link, and returns the changed link. The version is the one that the user saw. If it
// is not the current one, nothing is saved, and ChangeParentage returns the current link with ErrChanged. The same kind
// again is not a change, so it is not recorded. A link that becomes the second birth link also makes a union of the two
// parents (GEN-012).
func (s *Service) ChangeParentage(ctx context.Context, user, tree, child, id shared.ID, version int64, kind string) (Parentage, error) {
	return s.changeLink(ctx, user, tree, child, id, version, func(ctx context.Context, before Parent, all []Parent) (Parentage, string, error) {
		parentage, err := before.change(kind)
		if err != nil || parentage.Version == before.Version {
			return parentage, "", err
		}
		if err := s.checkParent(ctx, tree, Parent{Parentage: parentage, Sex: before.Sex}, all, nil); err != nil {
			return Parentage{}, "", err
		}
		return parentage, commandChangeParentage, s.store.SaveParentage(ctx, tree, parentage)
	})
}

// DeleteParentage deletes a link, and returns it as it was. Both people stay. An older version gives the same result as in
// ChangeParentage.
func (s *Service) DeleteParentage(ctx context.Context, user, tree, child, id shared.ID, version int64) (Parentage, error) {
	return s.changeLink(ctx, user, tree, child, id, version, func(ctx context.Context, before Parent, _ []Parent) (Parentage, string, error) {
		return before.Parentage, commandDeleteParentage, s.store.DeleteParentage(ctx, tree, id)
	})
}

// changeLink runs the work on a link that is locked and has this version. The work gets the link and all links of the
// child. It returns the link for the caller and the command to record, or no command when nothing changed.
func (s *Service) changeLink(ctx context.Context, user, tree, child, id shared.ID, version int64,
	work func(ctx context.Context, before Parent, all []Parent) (Parentage, string, error)) (Parentage, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Parentage{}, err
	}
	var parentage Parentage
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// The order of the locks is the same as in AddParentage.
		if err := s.store.LockLinks(ctx, tree); err != nil {
			return err
		}
		if _, err := s.store.PersonForChange(ctx, tree, child); err != nil {
			return err
		}
		all, err := s.store.Parents(ctx, tree, child)
		if err != nil {
			return err
		}
		index := slices.IndexFunc(all, func(parent Parent) bool { return parent.ID == id })
		if index < 0 {
			return ErrNotFound
		}
		before := all[index]
		if before.Version != version {
			parentage = before.Parentage
			return ErrChanged
		}
		var command string
		if parentage, command, err = work(ctx, before, all); err != nil || command == "" {
			return err
		}
		err = s.changes.Record(ctx, Change{
			Tree: tree, User: user, Command: command, Subject: id, Person: child, ParentageBefore: &before.Parentage,
		})
		if err != nil || command != commandChangeParentage {
			return err
		}
		return s.uniteBirthParents(ctx, user, tree, parentage, all)
	})
	if err != nil && !errors.Is(err, ErrChanged) {
		return Parentage{}, err
	}
	return parentage, err
}

// checkSex says why the person can't have their sex next to the other birth parents of their children, or returns nil
// (ONT-021). The links must be locked.
func (s *Service) checkSex(ctx context.Context, person Person) error {
	if person.Sex == nil {
		return nil
	}
	others, err := s.store.OtherBirthParents(ctx, person.Tree, person.ID)
	if err != nil {
		return err
	}
	for _, other := range others {
		if err := secondBirthParent(person.Sex, other.Sex); err != nil {
			return err
		}
	}
	return nil
}

// checkParent compares the parent with everything in the tree that it could disagree with. The others are all links of the
// child. It acts as if the ignored links did not exist. The links must be locked.
func (s *Service) checkParent(ctx context.Context, tree shared.ID, parent Parent, others []Parent, ignored []shared.ID) error {
	others = slices.DeleteFunc(slices.Clone(others), func(other Parent) bool { return slices.Contains(ignored, other.ID) })
	if err := parent.fits(others); err != nil {
		return err
	}
	if !slices.Contains(AncestorKinds, parent.Kind) {
		return nil
	}
	circle, err := s.store.IsAncestor(ctx, tree, parent.Child, parent.Parent, ignored)
	if err != nil {
		return err
	}
	if circle {
		return ErrOwnAncestor
	}
	return nil
}
