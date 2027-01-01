// Package trees asks the context Trees what Genealogy needs to know about a tree.
package trees

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

// Access answers with the help of the service of Trees.
type Access struct {
	*trees.Service
}

// NewAccess returns the answers of this service.
func NewAccess(service *trees.Service) Access {
	return Access{service}
}

// Languages returns genealogy.ErrNotFound if the user may not read the tree.
func (a Access) Languages(ctx context.Context, user, tree shared.ID) (genealogy.Languages, error) {
	found, err := a.Get(ctx, user, tree)
	if errors.Is(err, trees.ErrNotFound) {
		return genealogy.Languages{}, genealogy.ErrNotFound
	}
	if err != nil {
		return genealogy.Languages{}, err
	}
	return genealogy.Languages{Main: genealogy.Language(found.MainLanguage), Second: (*genealogy.Language)(found.SecondLanguage)}, nil
}
