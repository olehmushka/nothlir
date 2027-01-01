package genealogy_test

import (
	"context"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// deletedBetween is a store in which the parent is deleted after the first question about links.
type deletedBetween struct {
	*ports
	child, parent shared.ID
	isDeleted     bool
}

func (s *deletedBetween) LinksOf(context.Context, shared.ID, []shared.ID) ([]genealogy.Parentage, []genealogy.Union, error) {
	if s.isDeleted {
		return nil, nil, nil
	}
	return []genealogy.Parentage{{ID: s.parent, Child: s.child, Parent: s.parent}}, nil, nil
}

func (s *deletedBetween) People(context.Context, shared.ID, []shared.ID) ([]genealogy.Person, error) {
	s.isDeleted = true
	return []genealogy.Person{{ID: s.child}}, nil
}

// GEN-017
func TestGEN017PersonDeletedWhileOthersAreReadIsNotAmongThem(t *testing.T) {
	p := &ports{mayRead: true}
	store := &deletedBetween{ports: p, child: shared.NewID(), parent: shared.NewID()}
	around, err := genealogy.NewService(store, p, p, p).Around(t.Context(), shared.NewID(), shared.NewID(), store.child, 3)
	if err != nil || len(around.People) != 1 || around.People[0].ID != store.child || len(around.Parentages) != 0 {
		t.Errorf("around = %+v, %v, want only the child without links", around, err)
	}
}
