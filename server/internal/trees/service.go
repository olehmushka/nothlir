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
	store Store
}

// NewService returns a service that keeps its trees in the store.
func NewService(store Store) *Service {
	return &Service{store: store}
}

// Create saves a new tree. The user becomes its owner.
func (s *Service) Create(ctx context.Context, user shared.ID, name, mainLanguage string, secondLanguage *string) (Tree, error) {
	tree, err := New(user, name, mainLanguage, secondLanguage)
	if err != nil {
		return Tree{}, err
	}
	if err := s.store.Add(ctx, tree); err != nil {
		return Tree{}, err
	}
	return tree, nil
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
