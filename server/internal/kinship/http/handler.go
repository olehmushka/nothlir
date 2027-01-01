// Package http answers the messages about how people are related.
package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/kinship"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Users knows who sends the request.
type Users interface {
	CurrentUser(ctx context.Context) (shared.ID, error)
}

// Handler translates between the messages of api/openapi.yaml and the domain.
type Handler struct {
	service *kinship.Service
	users   Users
}

// NewHandler returns a handler that asks users who sends each request.
func NewHandler(service *kinship.Service, users Users) *Handler {
	return &Handler{service: service, users: users}
}

// GetTreeView gives the people, links and generations around a person.
func (h *Handler) GetTreeView(ctx context.Context, request api.GetTreeViewRequestObject) (api.GetTreeViewResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	view, err := h.service.TreeView(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, kinship.ErrNotFound) {
		return api.GetTreeView404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	// The lists are never nil, because the client expects [] and not null.
	answer := api.GetTreeView200JSONResponse{
		People:     make([]api.ViewedPerson, 0, len(view.People)),
		Parentages: make([]api.ViewedParentage, 0, len(view.Parentages)),
		Unions:     make([]api.ViewedUnion, 0, len(view.Unions)),
	}
	for _, person := range view.People {
		answer.People = append(answer.People, api.ViewedPerson{
			Id:         api.ID(person.ID),
			Generation: person.Generation,
			Name:       nameFormMessage(person.Name),
			SecondName: nameFormMessage(person.SecondName),
			Sex:        (*api.SexValue)(optional(person.Sex)),
		})
	}
	for _, link := range view.Parentages {
		answer.Parentages = append(answer.Parentages, api.ViewedParentage{
			Id: api.ID(link.ID), Kind: api.ParentageKind(link.Kind), ChildId: api.ID(link.Child), ParentId: api.ID(link.Parent),
		})
	}
	for _, union := range view.Unions {
		answer.Unions = append(answer.Unions, api.ViewedUnion{
			Id: api.ID(union.ID), PartnerIds: []api.ID{api.ID(union.Partners[0]), api.ID(union.Partners[1])},
		})
	}
	return answer, nil
}

// GetRelatives gives the parents, partners, children, brothers and sisters of a person.
func (h *Handler) GetRelatives(ctx context.Context, request api.GetRelativesRequestObject) (api.GetRelativesResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	relatives, err := h.service.Relatives(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, kinship.ErrNotFound) {
		return api.GetRelatives404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	// The lists are never nil, because the client expects [] and not null.
	answer := api.GetRelatives200JSONResponse{
		People:   make([]api.RelatedPerson, 0, len(relatives.People)),
		Parents:  parentMessages(relatives.Parents),
		Partners: make([]api.RelatedPartner, 0, len(relatives.Partners)),
		Children: make([]api.RelatedChild, 0, len(relatives.Children)),
		Siblings: make([]api.RelatedSibling, 0, len(relatives.Siblings)),
	}
	for _, person := range relatives.People {
		answer.People = append(answer.People, api.RelatedPerson{
			Id:         api.ID(person.ID),
			Name:       nameFormMessage(person.Name),
			SecondName: nameFormMessage(person.SecondName),
			Sex:        (*api.SexValue)(optional(person.Sex)),
		})
	}
	for _, partner := range relatives.Partners {
		answer.Partners = append(answer.Partners, api.RelatedPartner{PersonId: api.ID(partner.Person), Union: unionMessage(partner.Union)})
	}
	for _, child := range relatives.Children {
		answer.Children = append(answer.Children, api.RelatedChild{
			PersonId: api.ID(child.Person), Parentages: parentageMessages(child.Links), OtherParents: parentMessages(child.OtherParents),
		})
	}
	for _, sibling := range relatives.Siblings {
		message := api.RelatedSibling{PersonId: api.ID(sibling.Person), BirthParentMissing: sibling.BirthParentMissing}
		for _, parent := range sibling.SharedParents {
			message.SharedParents = append(message.SharedParents, api.SharedParent{PersonId: api.ID(parent.Person), Birth: parent.Birth})
		}
		answer.Siblings = append(answer.Siblings, message)
	}
	return answer, nil
}

func parentMessages(parents []kinship.Parent) []api.RelatedParent {
	messages := make([]api.RelatedParent, 0, len(parents))
	for _, parent := range parents {
		messages = append(messages, api.RelatedParent{PersonId: api.ID(parent.Person), Parentages: parentageMessages(parent.Links)})
	}
	return messages
}

func parentageMessages(links []kinship.Parentage) []api.Parentage {
	messages := make([]api.Parentage, 0, len(links))
	for _, link := range links {
		messages = append(messages, api.Parentage{
			Id: api.ID(link.ID), Status: api.ClaimStatus(link.Status), Version: link.Version, Kind: api.ParentageKind(link.Kind),
			ChildId: api.ID(link.Child), ParentId: api.ID(link.Parent),
		})
	}
	return messages
}

func unionMessage(union kinship.Union) api.Union {
	message := api.Union{Id: api.ID(union.ID), PartnerIds: []api.ID{api.ID(union.Partners[0]), api.ID(union.Partners[1])}}
	if kind := union.Kind; kind != nil {
		message.Kind = &api.UnionKind{
			Id: api.ID(kind.ID), Status: api.ClaimStatus(kind.Status), Version: kind.Version, Value: api.UnionKindValue(kind.Value),
		}
	}
	return message
}

// nameFormMessage returns nil for a form that is not shown.
func nameFormMessage(form *kinship.NameForm) *api.NameForm {
	if form == nil {
		return nil
	}
	return &api.NameForm{
		Language:   form.Language,
		Script:     form.Script,
		Original:   form.Original,
		FullName:   form.FullName,
		GivenName:  optional(form.GivenName),
		Patronymic: optional(form.Patronymic),
		Surname:    optional(form.Surname),
		Prefix:     optional(form.Prefix),
		Suffix:     optional(form.Suffix),
	}
}

// optional leaves an empty text out of the message.
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
