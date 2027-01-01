// Package genealogy asks the context Genealogy for the people and links that Kinship needs.
package genealogy

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/kinship"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Families answers with the help of the service of Genealogy.
type Families struct {
	service *genealogy.Service
}

// NewFamilies returns the answers of this service.
func NewFamilies(service *genealogy.Service) Families {
	return Families{service}
}

// Around returns kinship.ErrNotFound if the person is not in the tree, and also if the user may not read the tree.
func (f Families) Around(ctx context.Context, user, tree, person shared.ID, limit int) (kinship.Family, error) {
	around, err := f.service.Around(ctx, user, tree, person, limit)
	if errors.Is(err, genealogy.ErrNotFound) {
		return kinship.Family{}, kinship.ErrNotFound
	}
	if err != nil {
		return kinship.Family{}, err
	}
	var family kinship.Family
	for _, person := range around.People {
		someone := kinship.Person{ID: person.ID, Name: nameForm(person.Name), SecondName: nameForm(person.SecondName)}
		if person.Sex != nil {
			someone.Sex = string(person.Sex.Value)
		}
		family.People = append(family.People, someone)
	}
	for _, link := range around.Parentages {
		family.Parentages = append(family.Parentages, kinship.Parentage{
			ID: link.ID, Status: string(link.Status), Version: link.Version, Kind: kinship.ParentageKind(link.Kind), Child: link.Child, Parent: link.Parent,
		})
	}
	for _, union := range around.Unions {
		family.Unions = append(family.Unions, kinship.Union{ID: union.ID, Partners: union.Partners, Kind: unionKind(union.Kind)})
	}
	return family, nil
}

// unionKind returns nil for a kind that is not known.
func unionKind(kind *genealogy.UnionKind) *kinship.UnionKind {
	if kind == nil {
		return nil
	}
	return &kinship.UnionKind{ID: kind.ID, Status: string(kind.Status), Version: kind.Version, Value: string(kind.Value)}
}

// nameForm returns nil for a form that is not shown.
func nameForm(form *genealogy.Form) *kinship.NameForm {
	if form == nil {
		return nil
	}
	return &kinship.NameForm{
		Language:   string(form.Language),
		Script:     string(form.Script),
		Original:   form.Original,
		FullName:   form.FullName,
		GivenName:  form.Parts.GivenName,
		Patronymic: form.Parts.Patronymic,
		Surname:    form.Parts.Surname,
		Prefix:     form.Parts.Prefix,
		Suffix:     form.Parts.Suffix,
	}
}
