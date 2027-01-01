package genealogy

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ErrNotFound does not say if the person or the tree is missing, or if the user is not a member (MAP-003).
var ErrNotFound = errors.New("the person or the tree does not exist, or the user is not a member")

// Store keeps the people with their claims. It does not check access.
type Store interface {
	// Add saves a new person with all their claims.
	Add(ctx context.Context, person Person) error
	// Person returns ErrNotFound if there is no such person in this tree.
	Person(ctx context.Context, tree, id shared.ID) (Person, error)
}

// commandAdd is in the records of users, so it must never change.
const commandAdd = "add_person"

// Change says who changed something in a tree, and with which command (MAP-006).
type Change struct {
	Tree    shared.ID
	User    shared.ID
	Command string
	// Subject is the thing that changed.
	Subject shared.ID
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
		if err := s.store.Add(ctx, person); err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandAdd, Subject: person.ID})
	})
	if err != nil {
		return Person{}, err
	}
	return person, nil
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
