package genealogy

import (
	"context"
	"errors"
	"time"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ErrNotFound does not say if the person, the claim, the union or the tree is missing, or if the user is not a member (MAP-003).
var ErrNotFound = errors.New("the thing or the tree does not exist, or the user is not a member")

// ErrChanged means that the user saw an older value than the current one (MAP-009).
var ErrChanged = errors.New("the value was changed after the user saw it")

// Store keeps the people with their claims. It does not check access.
type Store interface {
	// Add saves a new person with all their claims.
	Add(ctx context.Context, person Person) error
	// Person returns ErrNotFound if there is no such person in this tree.
	Person(ctx context.Context, tree, id shared.ID) (Person, error)
	// People returns those of these people who are in this tree, in no special order.
	People(ctx context.Context, tree shared.ID, ids []shared.ID) ([]Person, error)
	// LinksOf returns all links that have at least one of these people, each one once. Both the parentages and the unions are
	// in the order in which they were added.
	LinksOf(ctx context.Context, tree shared.ID, people []shared.ID) ([]Parentage, []Union, error)
	// StartWith makes the person the first one if the tree has no first person yet.
	StartWith(ctx context.Context, tree, person shared.ID) error
	// FirstPerson returns nil if the tree is empty.
	FirstPerson(ctx context.Context, tree shared.ID) (*FirstPerson, error)
	// FirstPersonForChange is like FirstPerson, but other choices in this tree wait until the transaction ends.
	FirstPersonForChange(ctx context.Context, tree shared.ID) (*FirstPerson, error)
	// SaveFirstPerson replaces the first person of a tree that has one.
	SaveFirstPerson(ctx context.Context, tree shared.ID, first FirstPerson) error
	// AddedFirst returns the person who was added before all others in this tree. It returns ErrNotFound if the tree is empty.
	AddedFirst(ctx context.Context, tree shared.ID) (shared.ID, error)
	// ForgetFirstPerson leaves an empty tree without a first person.
	ForgetFirstPerson(ctx context.Context, tree shared.ID) error
	// PersonForDeletion is like Person, but all other changes of people in this tree wait until the transaction ends. It comes
	// after LockLinks.
	PersonForDeletion(ctx context.Context, tree, id shared.ID) (Person, error)
	// DeletePerson hides the person and all their links from every other method, and takes them out of the list. Nothing that
	// is known about them is lost (D0012).
	DeletePerson(ctx context.Context, tree, id shared.ID) error
	// RestorePerson takes back DeletePerson, but leaves the person out of the list. It returns the time of the deletion, or
	// ErrNotFound if no such person is deleted in this tree. It comes after LockLinks.
	RestorePerson(ctx context.Context, tree, id shared.ID) (time.Time, error)
	// DeletedPart returns at most this many deleted people who come after the place, or the first ones without a place. The
	// newest deletion is the first one.
	DeletedPart(ctx context.Context, tree shared.ID, after *DeletedPlace, count int) ([]DeletedEntry, error)
	// PersonForChange is like Person, but other changes of this person wait until the transaction ends.
	PersonForChange(ctx context.Context, tree, id shared.ID) (Person, error)
	// AddName puts a new name after the other names of the person.
	AddName(ctx context.Context, tree, person shared.ID, name Name) error
	// SaveName replaces a name that exists, with all its forms.
	SaveName(ctx context.Context, tree shared.ID, name Name) error
	// DeleteName removes a name with all its forms. The name must not be the chosen one in the store any more.
	DeleteName(ctx context.Context, tree, name shared.ID) error
	// SaveMainName saves the chosen name and the version of the person.
	SaveMainName(ctx context.Context, person Person) error
	// SaveSex adds or replaces the sex of the person, or removes it when it is nil.
	SaveSex(ctx context.Context, person Person) error
	// LockLinks makes other changes of links in this tree wait until the transaction ends. It comes before all other locks.
	LockLinks(ctx context.Context, tree shared.ID) error
	// Parents returns all links of the child to their parents, in no special order.
	Parents(ctx context.Context, tree, child shared.ID) ([]Parent, error)
	// IsAncestor says if links of AncestorKinds lead up from the person to the ancestor. It does not use the ignored links.
	IsAncestor(ctx context.Context, tree, ancestor, person shared.ID, ignored []shared.ID) (bool, error)
	// OtherBirthParents returns the birth links from the birth children of the parent to their other parents.
	OtherBirthParents(ctx context.Context, tree, parent shared.ID) ([]Parent, error)
	// AddParentage saves a new link between two people of this tree.
	AddParentage(ctx context.Context, tree shared.ID, parentage Parentage) error
	// SaveParentage saves the kind, the status and the version of a link that exists.
	SaveParentage(ctx context.Context, tree shared.ID, parentage Parentage) error
	// DeleteParentage removes a link, and no person.
	DeleteParentage(ctx context.Context, tree, parentage shared.ID) error
	// Union returns ErrNotFound if there is no such union in this tree.
	Union(ctx context.Context, tree, id shared.ID) (Union, error)
	// UnionOf returns ErrNotFound if the two people have no union.
	UnionOf(ctx context.Context, tree shared.ID, partners Partners) (Union, error)
	// AddUnion saves a new union after the other ones. It forgets that the user deleted a union of these two people.
	AddUnion(ctx context.Context, tree shared.ID, union Union) error
	// SaveUnionKind adds or replaces the kind of the union, or removes it when it is nil.
	SaveUnionKind(ctx context.Context, tree shared.ID, union Union) error
	// DeleteUnion removes a union with its kind, and no person. It remembers that the user deleted the union of these two
	// people, so that it is not created again by itself (GEN-012).
	DeleteUnion(ctx context.Context, tree shared.ID, union Union) error
	// IsUnionDeleted says if the user deleted the union of these two people, and did not add it again.
	IsUnionDeleted(ctx context.Context, tree shared.ID, partners Partners) (bool, error)
	// PrepareList makes the list of the tree again if it was made for another main language, or never.
	PrepareList(ctx context.Context, tree shared.ID, language Language) error
	// SaveInList puts a new or changed person in their place, in the language that the list was made for.
	SaveInList(ctx context.Context, person Person) error
	// ListPart returns at most this many people who come after the place, or the first ones without a place. With a start,
	// it returns only those who have a name in FilteredNames that starts with it.
	ListPart(ctx context.Context, tree shared.ID, start string, after *Place, count int) ([]ListEntry, error)
}

// The names of the commands are in the records of users, so they must never change.
const (
	commandAdd               = "add_person"
	commandDeletePerson      = "delete_person"
	commandRestorePerson     = "restore_person"
	commandAddName           = "add_name"
	commandChangeName        = "change_name"
	commandDeleteName        = "delete_name"
	commandChooseMainName    = "choose_main_name"
	commandSetSex            = "set_sex"
	commandChangeSex         = "change_sex"
	commandClearSex          = "clear_sex"
	commandAddParentage      = "add_parentage"
	commandChangeParentage   = "change_parentage"
	commandDeleteParentage   = "delete_parentage"
	commandAddUnion          = "add_union"
	commandSetUnionKind      = "set_union_kind"
	commandChangeUnionKind   = "change_union_kind"
	commandClearUnionKind    = "clear_union_kind"
	commandDeleteUnion       = "delete_union"
	commandChooseFirstPerson = "choose_first_person"
)

// Change says who changed something in a tree, with which command, and what it was before (MAP-006).
type Change struct {
	Tree    shared.ID
	User    shared.ID
	Command string
	// Subject is the thing that changed: a person, a union or a claim. For the choice of the first person, it is the tree.
	Subject shared.ID
	// Person is the person whose claim changed, or the new person. The claim of a parentage belongs to
	// the child. A union belongs to two people, and the first person to the tree, so their changes have no person here.
	Person shared.ID
	// These are nil when the command created the subject. A deleted name has both the name and the person, because
	// the person says which place the name had, and if it was the chosen one. A deleted person also has their links, and the
	// first person if it was this one.
	NameBefore      *Name
	SexBefore       *Sex
	PersonBefore    *Person
	ParentageBefore *Parentage
	// UnionBefore is the whole union, also when only its kind changed. Then the subject is the kind.
	UnionBefore       *Union
	FirstPersonBefore *FirstPerson
	LinksBefore       *Links
	// DeletedBefore is when a restored person was deleted.
	DeletedBefore *time.Time
}

// Changes keeps the records of all changes. It adds the time.
type Changes interface {
	Record(ctx context.Context, change Change) error
}

// Transactions saves everything that the work writes, or nothing if the work returns an error.
// The work must give its own ctx to the store and to the changes. This is how they know the transaction.
type Transactions interface {
	InTransaction(ctx context.Context, work func(ctx context.Context) error) error
}

// Access is what this context asks Trees before it reads or changes anything.
type Access interface {
	MayRead(ctx context.Context, user, tree shared.ID) (bool, error)
	MayChange(ctx context.Context, user, tree shared.ID) (bool, error)
	// Languages returns ErrNotFound if the user may not read the tree.
	Languages(ctx context.Context, user, tree shared.ID) (Languages, error)
}

// Service runs the commands and answers the questions of this context.
type Service struct {
	store        Store
	changes      Changes
	transactions Transactions
	access       Access
}

// NewService returns a service that keeps its people in the store, and records each change.
func NewService(store Store, changes Changes, transactions Transactions, access Access) *Service {
	return &Service{store: store, changes: changes, transactions: transactions, access: access}
}

// Add saves a new person. It returns ErrNotFound if the user may not change the tree, also when the values are wrong.
func (s *Service) Add(ctx context.Context, user, tree shared.ID, values NewPersonValues) (Person, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Person{}, err
	}
	person, err := NewPerson(tree, values)
	if err != nil {
		return Person{}, err
	}
	err = s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		return s.savePerson(ctx, user, person)
	})
	if err != nil {
		return Person{}, err
	}
	return person, nil
}

// savePerson saves a new person, their place in the list and the record. In an empty tree, they become the first person. It
// must run in a transaction.
func (s *Service) savePerson(ctx context.Context, user shared.ID, person Person) error {
	if err := s.store.Add(ctx, person); err != nil {
		return err
	}
	if err := s.store.StartWith(ctx, person.Tree, person.ID); err != nil {
		return err
	}
	if err := s.store.SaveInList(ctx, person); err != nil {
		return err
	}
	return s.changes.Record(ctx, Change{Tree: person.Tree, User: user, Command: commandAdd, Subject: person.ID, Person: person.ID})
}

// AddName adds one more name to a person, and returns the changed person.
func (s *Service) AddName(ctx context.Context, user, tree, id shared.ID, values NewNameValues) (Person, error) {
	return s.change(ctx, user, tree, id, func(ctx context.Context, person *Person) (*Change, error) {
		name, err := NewName(values.Type, values.Forms)
		if err != nil {
			return nil, err
		}
		person.Names = append(person.Names, name)
		return &Change{Command: commandAddName, Subject: name.ID}, s.store.AddName(ctx, tree, id, name)
	})
}

// ChangeName replaces a whole name with all its forms, and returns the changed person. The version is the one that the
// user saw. If it is not the current one, nothing is saved, and ChangeName returns the current person with ErrChanged.
// Values that are the same as before are not a change, so they are not recorded.
func (s *Service) ChangeName(ctx context.Context, user, tree, id, nameID shared.ID, version int64, values NewNameValues) (Person, error) {
	return s.change(ctx, user, tree, id, func(ctx context.Context, person *Person) (*Change, error) {
		before, ok := person.Name(nameID)
		if !ok {
			return nil, ErrNotFound
		}
		if before.Version != version {
			return nil, ErrChanged
		}
		name, err := before.change(values)
		if err != nil || name.Version == before.Version {
			return nil, err
		}
		for i := range person.Names {
			if person.Names[i].ID == nameID {
				person.Names[i] = name
			}
		}
		return &Change{Command: commandChangeName, Subject: nameID, NameBefore: &before}, s.store.SaveName(ctx, tree, name)
	})
}

// DeleteName deletes a name with all its forms, and returns the changed person. If the name was the chosen one, the person
// has no choice any more. An older version gives the same result as in ChangeName.
func (s *Service) DeleteName(ctx context.Context, user, tree, id, nameID shared.ID, version int64) (Person, error) {
	return s.change(ctx, user, tree, id, func(ctx context.Context, person *Person) (*Change, error) {
		name, ok := person.Name(nameID)
		if !ok {
			return nil, ErrNotFound
		}
		if name.Version != version {
			return nil, ErrChanged
		}
		return s.deleteName(ctx, person, name)
	})
}

// deleteName deletes a name of a locked person.
func (s *Service) deleteName(ctx context.Context, person *Person, name Name) (*Change, error) {
	before := *person
	*person = before.without(name.ID)
	// The choice is saved first, because the chosen name can't be deleted.
	if person.Version != before.Version {
		if err := s.store.SaveMainName(ctx, *person); err != nil {
			return nil, err
		}
	}
	change := Change{Command: commandDeleteName, Subject: name.ID, NameBefore: &name, PersonBefore: &before}
	return &change, s.store.DeleteName(ctx, person.Tree, name.ID)
}

// ChooseMainName makes a name of the person the main one, and returns the changed person. The version is the one of the
// person. An older version and an equal choice give the same results as in ChangeName.
func (s *Service) ChooseMainName(ctx context.Context, user, tree, id shared.ID, version int64, nameID shared.ID) (Person, error) {
	return s.change(ctx, user, tree, id, func(ctx context.Context, person *Person) (*Change, error) {
		if person.Version != version {
			return nil, ErrChanged
		}
		if _, ok := person.Name(nameID); !ok {
			return nil, ErrNotFound
		}
		if person.chooses(nameID) {
			return nil, nil
		}
		before := *person
		*person = before.choose(&nameID)
		return &Change{Command: commandChooseMainName, Subject: id, PersonBefore: &before}, s.store.SaveMainName(ctx, *person)
	})
}

// ChangeSex sets or changes the sex, or clears it when there is no value. Seen is nil when the user saw no sex. An older
// value and an equal value give the same results as in ChangeName. A sex that would give a child two birth mothers or two
// birth fathers is refused (ONT-021).
func (s *Service) ChangeSex(ctx context.Context, user, tree, id shared.ID, seen *SeenSex, value *string) (Person, error) {
	// A new link at the same time could break the rule together with this change, so both use the same lock.
	return s.changeAfter(ctx, user, tree, id, s.store.LockLinks, func(ctx context.Context, person *Person) (*Change, error) {
		before := person.Sex
		if !before.is(seen) {
			return nil, ErrChanged
		}
		sex, err := before.change(value)
		if err != nil || sex == before {
			return nil, err
		}
		person.Sex = sex
		if err := s.checkSex(ctx, *person); err != nil {
			return nil, err
		}
		change := Change{Command: commandChangeSex, SexBefore: before}
		switch {
		case before == nil:
			change.Command, change.Subject = commandSetSex, sex.ID
		case sex == nil:
			change.Command, change.Subject = commandClearSex, before.ID
		default:
			change.Subject = before.ID
		}
		return &change, s.store.SaveSex(ctx, *person)
	})
}

// change runs the work on a locked person, and records the change that it returns. Without a change, nothing is recorded.
// The work must not touch the person when it returns ErrChanged, because the caller then gets the current person.
func (s *Service) change(ctx context.Context, user, tree, id shared.ID, work func(ctx context.Context, person *Person) (*Change, error)) (Person, error) {
	return s.changeAfter(ctx, user, tree, id, noLock, work)
}

// noLock is for changes that break no rule about links.
func noLock(context.Context, shared.ID) error { return nil }

// changeAfter is like change, but takes a lock of the tree before the lock of the person.
func (s *Service) changeAfter(ctx context.Context, user, tree, id shared.ID, lock func(ctx context.Context, tree shared.ID) error,
	work func(ctx context.Context, person *Person) (*Change, error)) (Person, error) {
	return s.changeAll(ctx, user, tree, id, lock, func(ctx context.Context, person *Person) ([]Change, error) {
		change, err := work(ctx, person)
		if err != nil || change == nil {
			return nil, err
		}
		return []Change{*change}, nil
	})
}

// changeAll is like changeAfter, but the work can make many changes. Each one has its own record, in the same order.
func (s *Service) changeAll(ctx context.Context, user, tree, id shared.ID, lock func(ctx context.Context, tree shared.ID) error,
	work func(ctx context.Context, person *Person) ([]Change, error)) (Person, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Person{}, err
	}
	var person Person
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		err := lock(ctx, tree)
		if err != nil {
			return err
		}
		if person, err = s.store.PersonForChange(ctx, tree, id); err != nil {
			return err
		}
		changes, err := work(ctx, &person)
		if err != nil || len(changes) == 0 {
			return err
		}
		if err := s.store.SaveInList(ctx, person); err != nil {
			return err
		}
		for _, change := range changes {
			change.Tree, change.User, change.Person = tree, user, id
			if err := s.changes.Record(ctx, change); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil && !errors.Is(err, ErrChanged) {
		return Person{}, err
	}
	return person, err
}

// Get returns ErrNotFound if the person is not in the tree, and also if the user may not read the tree.
func (s *Service) Get(ctx context.Context, user, tree, id shared.ID) (Person, error) {
	if err := found(s.access.MayRead(ctx, user, tree)); err != nil {
		return Person{}, err
	}
	return s.store.Person(ctx, tree, id)
}

// found turns an answer of Access into an error.
func found(allowed bool, err error) error {
	if err == nil && !allowed {
		return ErrNotFound
	}
	return err
}
