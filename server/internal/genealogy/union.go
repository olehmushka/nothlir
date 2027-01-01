package genealogy

import (
	"bytes"
	"context"
	"errors"
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// The reasons to refuse a union.
var (
	// ErrUnionKindMalformed means a value that is not in the list. A kind that is not known is left out instead.
	ErrUnionKindMalformed = errors.New("the kind of the union is not marriage, civil partnership or living together")
	ErrUnionExists        = errors.New("the two people already have a union")
	ErrOwnPartner         = errors.New("nobody can be their own partner")
)

// UnionKindValue is what a claim about the kind of a union says.
type UnionKindValue string

// The values of the kind. "Not known" is not one of them, because then there is no claim.
const (
	Marriage         UnionKindValue = "marriage"
	CivilPartnership UnionKindValue = "civil_partnership"
	LivingTogether   UnionKindValue = "living_together"
)

// UnionKind is a claim about the kind of a union.
type UnionKind struct {
	ID     shared.ID
	Status Status
	// Version grows with each change (MAP-009).
	Version int64
	Value   UnionKindValue
}

// SeenUnionKind is the claim that the user saw before a change. The version alone is not enough, for the same reason as in
// SeenSex.
type SeenUnionKind struct {
	ID      shared.ID
	Version int64
}

func newUnionKind(value string) (*UnionKind, error) {
	kind := UnionKind{ID: shared.NewID(), Status: Open, Version: 1, Value: UnionKindValue(value)}
	switch kind.Value {
	case Marriage, CivilPartnership, LivingTogether:
		return &kind, nil
	}
	return nil, ErrUnionKindMalformed
}

// is says if the user saw this kind. Both are nil when the kind is not known.
func (k *UnionKind) is(seen *SeenUnionKind) bool {
	if k == nil || seen == nil {
		return k == nil && seen == nil
	}
	return *seen == SeenUnionKind{ID: k.ID, Version: k.Version}
}

// change returns the kind with another value and the next version. Without a value, it returns nil. If the value is the
// same, it returns the same pointer.
func (k *UnionKind) change(value *string) (*UnionKind, error) {
	if value == nil {
		return nil, nil
	}
	changed, err := newUnionKind(*value)
	if err != nil || k == nil {
		return changed, err
	}
	if changed.Value == k.Value {
		return k, nil
	}
	changed.ID, changed.Status, changed.Version = k.ID, k.Status, k.Version+1
	return changed, nil
}

// Partners are the two people of a union. The smaller ID is always the first one, so the same couple is always equal.
type Partners [2]shared.ID

// NewPartners puts the two people in their order, or refuses a person who is their own partner (ONT-031).
func NewPartners(one, other shared.ID) (Partners, error) {
	switch bytes.Compare(one[:], other[:]) {
	case 0:
		return Partners{}, ErrOwnPartner
	case 1:
		return Partners{other, one}, nil
	}
	return Partners{one, other}, nil
}

// Union is two people as a couple, married or not.
type Union struct {
	ID       shared.ID
	Partners Partners
	// Kind is nil when it is not known.
	Kind *UnionKind
}

// NewUnionValues is what the user says about a new union of a person.
type NewUnionValues struct {
	Partner shared.ID
	// Kind is nil when it is not known.
	Kind *string
}

func newUnion(person shared.ID, values NewUnionValues) (Union, error) {
	partners, err := NewPartners(person, values.Partner)
	if err != nil {
		return Union{}, err
	}
	union := Union{ID: shared.NewID(), Partners: partners}
	if values.Kind != nil {
		if union.Kind, err = newUnionKind(*values.Kind); err != nil {
			return Union{}, err
		}
	}
	return union, nil
}

// AddUnion makes a couple of two people of the tree. It returns ErrNotFound if one of them is not in the tree, or if the
// user may not change it, also when the values are wrong. If they already have a union, nothing is saved, and AddUnion
// returns the existing one with ErrUnionExists (ONT-023).
func (s *Service) AddUnion(ctx context.Context, user, tree, person shared.ID, values NewUnionValues) (Union, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Union{}, err
	}
	var union Union
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// Without this lock, two windows could both see that there is no union.
		err := s.store.LockLinks(ctx, tree)
		if err != nil {
			return err
		}
		union, err = s.unite(ctx, user, tree, person, values)
		return err
	})
	if err != nil && !errors.Is(err, ErrUnionExists) {
		return Union{}, err
	}
	return union, err
}

// unite is AddUnion inside a transaction that has locked the links.
func (s *Service) unite(ctx context.Context, user, tree, person shared.ID, values NewUnionValues) (Union, error) {
	for _, id := range []shared.ID{person, values.Partner} {
		if _, err := s.store.Person(ctx, tree, id); err != nil {
			return Union{}, err
		}
	}
	union, err := newUnion(person, values)
	if err != nil {
		return Union{}, err
	}
	existing, err := s.store.UnionOf(ctx, tree, union.Partners)
	if err == nil {
		return existing, ErrUnionExists
	}
	if !errors.Is(err, ErrNotFound) {
		return Union{}, err
	}
	return union, s.saveNewUnion(ctx, user, tree, union)
}

func (s *Service) saveNewUnion(ctx context.Context, user, tree shared.ID, union Union) error {
	if err := s.store.AddUnion(ctx, tree, union); err != nil {
		return err
	}
	return s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandAddUnion, Subject: union.ID})
}

// uniteBirthParents makes a union when the link gives the child a second birth parent. It does nothing if the two parents
// have a union, or had one that the user deleted (GEN-012). The others are all links of the child, and can hold this link
// as it was before a change. The links must be locked. Only commands of the user call this, because an import creates only
// the unions that are in the file.
func (s *Service) uniteBirthParents(ctx context.Context, user, tree shared.ID, link Parentage, others []Parent) error {
	if link.Kind != BirthParent {
		return nil
	}
	index := slices.IndexFunc(others, func(other Parent) bool { return other.ID != link.ID && other.Kind == BirthParent })
	if index < 0 {
		return nil
	}
	union, err := newUnion(link.Parent, NewUnionValues{Partner: others[index].Parent})
	if err != nil {
		return err
	}
	if _, err := s.store.UnionOf(ctx, tree, union.Partners); !errors.Is(err, ErrNotFound) {
		return err
	}
	deleted, err := s.store.IsUnionDeleted(ctx, tree, union.Partners)
	if err != nil || deleted {
		return err
	}
	return s.saveNewUnion(ctx, user, tree, union)
}

// ChangeUnionKind sets or changes the kind of a union, or clears it when there is no value. It returns the changed union.
// Seen is nil when the user saw that the kind is not known. If the user saw another kind than the current one, nothing is
// saved, and ChangeUnionKind returns the current union with ErrChanged. The same kind again is not a change, so it is not
// recorded.
func (s *Service) ChangeUnionKind(ctx context.Context, user, tree, id shared.ID, seen *SeenUnionKind, value *string) (Union, error) {
	return s.changeUnion(ctx, user, tree, id, seen, func(ctx context.Context, union *Union) (*Change, error) {
		before := union.Kind
		kind, err := before.change(value)
		if err != nil || kind == before {
			return nil, err
		}
		union.Kind = kind
		change := Change{Command: commandChangeUnionKind}
		switch {
		case before == nil:
			change.Command, change.Subject = commandSetUnionKind, kind.ID
		case kind == nil:
			change.Command, change.Subject = commandClearUnionKind, before.ID
		default:
			change.Subject = before.ID
		}
		return &change, s.store.SaveUnionKind(ctx, tree, *union)
	})
}

// DeleteUnion deletes a union with its kind, and returns it as it was. The two people and their links to children stay
// (GEN-012). An older kind gives the same result as in ChangeUnionKind.
func (s *Service) DeleteUnion(ctx context.Context, user, tree, id shared.ID, seen *SeenUnionKind) (Union, error) {
	return s.changeUnion(ctx, user, tree, id, seen, func(ctx context.Context, union *Union) (*Change, error) {
		return &Change{Command: commandDeleteUnion, Subject: id}, s.store.DeleteUnion(ctx, tree, *union)
	})
}

// changeUnion runs the work on a locked union with the kind that the user saw, and records the change that it returns.
// Without a change, nothing is recorded.
func (s *Service) changeUnion(ctx context.Context, user, tree, id shared.ID, seen *SeenUnionKind,
	work func(ctx context.Context, union *Union) (*Change, error)) (Union, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Union{}, err
	}
	var union Union
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		err := s.store.LockLinks(ctx, tree)
		if err != nil {
			return err
		}
		if union, err = s.store.Union(ctx, tree, id); err != nil {
			return err
		}
		if !union.Kind.is(seen) {
			return ErrChanged
		}
		before := union
		change, err := work(ctx, &union)
		if err != nil || change == nil {
			return err
		}
		change.Tree, change.User, change.UnionBefore = tree, user, &before
		return s.changes.Record(ctx, *change)
	})
	if err != nil && !errors.Is(err, ErrChanged) {
		return Union{}, err
	}
	return union, err
}
