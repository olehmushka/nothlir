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
