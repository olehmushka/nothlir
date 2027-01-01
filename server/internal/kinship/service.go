// Package kinship calculates how people are related, and what the tree around a person looks like. It stores nothing.
package kinship

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ErrNotFound does not say if the person or the tree is missing, or if the user is not a member (MAP-003).
var ErrNotFound = errors.New("the person or the tree does not exist, or the user is not a member")

// viewLimit is how many links away from the centre a person can be in a tree view.
const viewLimit = 3

// ParentageKind says how a parent is linked to a child (ONT-020).
type ParentageKind string

// The kinds of a parentage that decide the generations. All other kinds are treated in the same way.
const (
	BirthParent   ParentageKind = "birth"
	GeneticParent ParentageKind = "genetic"
)

// NameForm is a name in one language. A part without a text is empty.
type NameForm struct {
	Language, Script                               string
	Original                                       bool
	FullName                                       string
	GivenName, Patronymic, Surname, Prefix, Suffix string
}

// Person is what a tree view or a list of relatives shows about someone.
type Person struct {
	ID shared.ID
	// Name is the main name in the main language of the tree. It is nil when the person has no name.
	Name *NameForm
	// SecondName is the same name in the second language. It is nil when there is no such language, or when it would show
	// the same form again.
	SecondName *NameForm
	// Sex is empty when it is unknown.
	Sex string
}

// Parentage is a link from a child to a parent.
type Parentage struct {
	ID shared.ID
	// Status is what the user decided about this claim.
	Status string
	// Version grows with each change (MAP-009).
	Version       int64
	Kind          ParentageKind
	Child, Parent shared.ID
}

// Union is a link between two partners.
type Union struct {
	ID       shared.ID
	Partners [2]shared.ID
	// Kind is nil when it is not known.
	Kind *UnionKind
}

// UnionKind is a claim about the kind of a union.
type UnionKind struct {
	ID shared.ID
	// Status is what the user decided about this claim.
	Status string
	// Version grows with each change (MAP-009).
	Version int64
	Value   string
}

// Family is the people near one person, and all links between them.
type Family struct {
	// People has each person once. The one in the centre is the first.
	People []Person
	// Links near the centre come before others.
	Parentages []Parentage
	Unions     []Union
}

// Genealogy is what this context asks about people and links.
type Genealogy interface {
	// Around returns everyone who is at most this many links away from the person. It returns ErrNotFound if the person is
	// not in the tree, and also if the user may not read the tree.
	Around(ctx context.Context, user, tree, person shared.ID, limit int) (Family, error)
}

// Access is what this context asks Trees before it reads anything.
type Access interface {
	MayRead(ctx context.Context, user, tree shared.ID) (bool, error)
}

// Service answers the questions of this context.
type Service struct {
	genealogy Genealogy
	access    Access
}

// NewService returns a service that asks these two contexts.
func NewService(genealogy Genealogy, access Access) *Service {
	return &Service{genealogy: genealogy, access: access}
}

// ViewedPerson is a person with their place in the view.
type ViewedPerson struct {
	Person
	// Generation is the row. The centre is in 0, parents are in -1 and children in +1 (KIN-029).
	Generation int
}

// View is a tree view: people, links and generations around a person, ready to be drawn.
type View struct {
	// People has each person once (KIN-020). The one in the centre is the first.
	People []ViewedPerson
	// Parentages and Unions are all links between these people, also those that nobody needs to reach them.
	Parentages []Parentage
	Unions     []Union
}

// TreeView returns the tree around a person. It returns ErrNotFound if the person is not in the tree, and also if the user
// may not read the tree.
func (s *Service) TreeView(ctx context.Context, user, tree, person shared.ID) (View, error) {
	family, err := s.around(ctx, user, tree, person, viewLimit)
	if err != nil {
		return View{}, err
	}
	generations := family.generations()
	view := View{Parentages: family.Parentages, Unions: family.Unions}
	for i, person := range family.People {
		view.People = append(view.People, ViewedPerson{Person: person, Generation: generations[i]})
	}
	return view, nil
}

// around checks the access first, and then asks for everyone who is at most this many links away from the person.
func (s *Service) around(ctx context.Context, user, tree, person shared.ID, limit int) (Family, error) {
	allowed, err := s.access.MayRead(ctx, user, tree)
	if err != nil {
		return Family{}, err
	}
	if !allowed {
		return Family{}, ErrNotFound
	}
	return s.genealogy.Around(ctx, user, tree, person, limit)
}
