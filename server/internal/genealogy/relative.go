package genealogy

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// The reasons to refuse a relative, next to the reasons of the person, the parentage and the union.
var (
	// ErrRelativeMalformed means an unknown relation, a value that does not belong to the relation, or not exactly one of a
	// new and an existing person.
	ErrRelativeMalformed = errors.New("the values do not fit the relation")
	// ErrNoSharedParent means that the user must choose, because a parent of one of the two is known.
	ErrNoSharedParent = errors.New("a parent is known, but no shared parent was chosen")
	ErrNotAParent     = errors.New("the shared parent is not a parent of the person")
)

// Relation says what the relative is to the person.
type Relation string

// The relations that a relative can have. A sibling is a brother or a sister.
const (
	ParentRelation  Relation = "parent"
	ChildRelation   Relation = "child"
	PartnerRelation Relation = "partner"
	SiblingRelation Relation = "sibling"
)

// NewRelativeValues is what the user says about a relative of a person.
type NewRelativeValues struct {
	Relation string
	// New has the values of a new person. Existing is someone who is already in the tree. Exactly one of them is given.
	New      *NewPersonValues
	Existing *shared.ID
	// Kind is only for a parent or a child. A child has it with both parents.
	Kind string
	// OtherParent is only for a child. It is nil when the child is linked only to the person.
	OtherParent *shared.ID
	// SharedParents is only for a sibling. They are parents of the person.
	SharedParents []shared.ID
}

// check says if the values fit together, without looking at the tree.
func (v NewRelativeValues) check() error {
	if (v.New == nil) == (v.Existing == nil) {
		return ErrRelativeMalformed
	}
	kind, otherParent, sharedParents := v.Kind != "", v.OtherParent != nil, len(v.SharedParents) > 0
	fits := false
	switch Relation(v.Relation) {
	case ParentRelation:
		fits = !otherParent && !sharedParents
	case ChildRelation:
		fits = !sharedParents
	case PartnerRelation:
		fits = !kind && !otherParent && !sharedParents
	case SiblingRelation:
		fits = !kind && !otherParent
	}
	if !fits {
		return ErrRelativeMalformed
	}
	return nil
}

// people returns everyone who must already be in the tree, next to the person.
func (v NewRelativeValues) people() []shared.ID {
	var people []shared.ID
	for _, id := range []*shared.ID{v.Existing, v.OtherParent} {
		if id != nil {
			people = append(people, *id)
		}
	}
	return append(people, v.SharedParents...)
}

// AddedRelative is the result of AddRelative.
type AddedRelative struct {
	Person Person
	// Union is the existing union when AddRelative returns ErrUnionExists. Otherwise it is empty.
	Union Union
}

// AddRelative adds a parent, child, partner, brother or sister of a person, with all links (GEN-010). Everything is saved
// together, or nothing is. It follows the same rules as Add, AddParentage and AddUnion, and returns their errors. It returns
// ErrNotFound if someone is not in the tree, or if the user may not change it, also when the other values are wrong.
func (s *Service) AddRelative(ctx context.Context, user, tree, id shared.ID, values NewRelativeValues) (AddedRelative, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return AddedRelative{}, err
	}
	if err := values.check(); err != nil {
		return AddedRelative{}, err
	}
	var added AddedRelative
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// The order of the locks is the same as in AddParentage.
		if err := s.store.LockLinks(ctx, tree); err != nil {
			return err
		}
		if _, err := s.store.PersonForChange(ctx, tree, id); err != nil {
			return err
		}
		for _, other := range values.people() {
			if _, err := s.store.Person(ctx, tree, other); err != nil {
				return err
			}
		}
		relative, err := s.relative(ctx, user, tree, values)
		if err != nil {
			return err
		}
		added.Person = relative
		switch Relation(values.Relation) {
		case ParentRelation:
			_, err = s.linkParent(ctx, user, tree, id, NewParentageValues{Parent: relative.ID, Kind: values.Kind})
		case ChildRelation:
			err = s.linkChild(ctx, user, tree, id, relative.ID, values)
		case PartnerRelation:
			added.Union, err = s.unite(ctx, user, tree, id, NewUnionValues{Partner: relative.ID})
		case SiblingRelation:
			err = s.linkSibling(ctx, user, tree, id, relative.ID, values.SharedParents)
		}
		return err
	})
	if errors.Is(err, ErrUnionExists) {
		return AddedRelative{Union: added.Union}, err
	}
	if err != nil {
		return AddedRelative{}, err
	}
	return AddedRelative{Person: added.Person}, nil
}

// relative saves the new person, or reads the existing one.
func (s *Service) relative(ctx context.Context, user, tree shared.ID, values NewRelativeValues) (Person, error) {
	if values.Existing != nil {
		return s.store.Person(ctx, tree, *values.Existing)
	}
	person, err := NewPerson(tree, *values.New)
	if err != nil {
		return Person{}, err
	}
	return person, s.savePerson(ctx, user, person)
}

// linkChild links the child to the person, and to the other parent if there is one.
func (s *Service) linkChild(ctx context.Context, user, tree, person, child shared.ID, values NewRelativeValues) error {
	parents := []shared.ID{person}
	if values.OtherParent != nil {
		parents = append(parents, *values.OtherParent)
	}
	for _, parent := range parents {
		if _, err := s.linkParent(ctx, user, tree, child, NewParentageValues{Parent: parent, Kind: values.Kind}); err != nil {
			return err
		}
	}
	return nil
}

// linkSibling gives the sibling the same links to the shared parents as the person has. If no parent of the two is known,
// it creates one without a name for both (GEN-011).
func (s *Service) linkSibling(ctx context.Context, user, tree, person, sibling shared.ID, sharedParents []shared.ID) error {
	links, err := s.store.Parents(ctx, tree, person)
	if err != nil {
		return err
	}
	if len(sharedParents) == 0 {
		others, err := s.store.Parents(ctx, tree, sibling)
		if err != nil {
			return err
		}
		if len(links) > 0 || len(others) > 0 {
			return ErrNoSharedParent
		}
		return s.linkUnknownParent(ctx, user, tree, person, sibling)
	}
	for _, parent := range sharedParents {
		isParent := false
		for _, link := range links {
			if link.Parent != parent {
				continue
			}
			isParent = true
			if _, err := s.linkParent(ctx, user, tree, sibling, NewParentageValues{Parent: parent, Kind: string(link.Kind)}); err != nil {
				return err
			}
		}
		if !isParent {
			return ErrNotAParent
		}
	}
	return nil
}

// linkUnknownParent creates a birth parent without a name for these children.
func (s *Service) linkUnknownParent(ctx context.Context, user, tree shared.ID, children ...shared.ID) error {
	parent, err := NewPerson(tree, NewPersonValues{})
	if err != nil {
		return err
	}
	if err := s.savePerson(ctx, user, parent); err != nil {
		return err
	}
	for _, child := range children {
		if _, err := s.linkParent(ctx, user, tree, child, NewParentageValues{Parent: parent.ID, Kind: string(BirthParent)}); err != nil {
			return err
		}
	}
	return nil
}
