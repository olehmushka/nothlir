package trees

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Store keeps the trees. It does not check access.
type Store interface {
	Add(ctx context.Context, tree Tree) error
	// Tree returns ErrNotFound if there is no such tree.
	Tree(ctx context.Context, id shared.ID) (Tree, error)
	// TreesOf returns the trees of an owner, sorted by name.
	TreesOf(ctx context.Context, owner shared.ID) ([]Tree, error)
	// TreeForChange is like Tree, but other changes of this tree wait until the transaction ends.
	TreeForChange(ctx context.Context, id shared.ID) (Tree, error)
	// Save replaces a tree that exists.
	Save(ctx context.Context, tree Tree) error
}

// The names of the commands are in the records of users, so they must never change.
const (
	commandCreate = "create_tree"
	commandChange = "change_tree"
)

// Change says who changed a tree, with which command, and what it was before (MAP-006).
type Change struct {
	Tree    shared.ID
	User    shared.ID
	Command string
	// Before is nil when the command created the tree.
	Before *Tree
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

// Users knows who sends the request.
type Users interface {
	CurrentUser(ctx context.Context) (shared.ID, error)
}

// Access is what other contexts ask before they read or change anything in a tree.
// A tree that does not exist gives the same answer as a tree of another user (MAP-003).
type Access interface {
	MayRead(ctx context.Context, user, tree shared.ID) (bool, error)
	MayChange(ctx context.Context, user, tree shared.ID) (bool, error)
}

// localUserID is in the databases of users, so it must never change.
var localUserID = shared.ID(uuid.MustParse("019b76da-a800-7c3e-9f41-6d2b8e05a713"))

// LocalUser sends every request until sign-in exists (TRE-008).
type LocalUser struct{}

// CurrentUser always returns the same user.
func (LocalUser) CurrentUser(context.Context) (shared.ID, error) {
	return localUserID, nil
}

// Service runs the commands and answers the questions of this context.
type Service struct {
	store        Store
	changes      Changes
	transactions Transactions
}

// NewService returns a service that keeps its trees in the store, and records each change.
func NewService(store Store, changes Changes, transactions Transactions) *Service {
	return &Service{store: store, changes: changes, transactions: transactions}
}

// Create saves a new tree. The user becomes its owner.
func (s *Service) Create(ctx context.Context, user shared.ID, name, mainLanguage string, secondLanguage *string) (Tree, error) {
	tree, err := New(user, name, mainLanguage, secondLanguage)
	if err != nil {
		return Tree{}, err
	}
	err = s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		if err := s.store.Add(ctx, tree); err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{Tree: tree.ID, User: user, Command: commandCreate})
	})
	if err != nil {
		return Tree{}, err
	}
	return tree, nil
}

// Change replaces the name and the languages of a tree. The version is the one that the user saw. If it is not the current
// one, nothing is saved, and Change returns the current tree with ErrChanged (MAP-009).
// Values that are the same as before are not a change, so they are not recorded.
func (s *Service) Change(ctx context.Context, user, id shared.ID, version int64, name, mainLanguage string, secondLanguage *string) (Tree, error) {
	var current, changed Tree
	err := s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		var err error
		if current, err = s.store.TreeForChange(ctx, id); err != nil {
			return err
		}
		if current.Owner != user {
			return ErrNotFound
		}
		if current.Version != version {
			return ErrChanged
		}
		if changed, err = current.change(name, mainLanguage, secondLanguage); err != nil {
			return err
		}
		if changed.Version == current.Version {
			return nil
		}
		if err := s.store.Save(ctx, changed); err != nil {
			return err
		}
		return s.changes.Record(ctx, Change{Tree: id, User: user, Command: commandChange, Before: &current})
	})
	if errors.Is(err, ErrChanged) {
		return current, ErrChanged
	}
	if err != nil {
		return Tree{}, err
	}
	return changed, nil
}

// Get returns ErrNotFound if the tree does not exist, and also if the user is not a member.
func (s *Service) Get(ctx context.Context, user, id shared.ID) (Tree, error) {
	tree, err := s.store.Tree(ctx, id)
	if err != nil {
		return Tree{}, err
	}
	if tree.Owner != user {
		return Tree{}, ErrNotFound
	}
	return tree, nil
}

// List returns the trees of the user, sorted by name.
func (s *Service) List(ctx context.Context, user shared.ID) ([]Tree, error) {
	return s.store.TreesOf(ctx, user)
}

// MayRead says if the user is a member of the tree.
func (s *Service) MayRead(ctx context.Context, user, tree shared.ID) (bool, error) {
	_, err := s.Get(ctx, user, tree)
	if errors.Is(err, ErrNotFound) {
		return false, nil
	}
	return err == nil, err
}

// MayChange gives the same answer as MayRead now, because the owner is the only member.
func (s *Service) MayChange(ctx context.Context, user, tree shared.ID) (bool, error) {
	return s.MayRead(ctx, user, tree)
}
