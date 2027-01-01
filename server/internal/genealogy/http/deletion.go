package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// GetLinks gives the links that are lost when the person is deleted.
func (h *Handler) GetLinks(ctx context.Context, request api.GetLinksRequestObject) (api.GetLinksResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	links, err := h.service.Links(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.GetLinks404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetLinks200JSONResponse(linksMessage(links)), nil
}

// DeletePerson deletes a person with all their links. The answer to an old list of links holds the current ones.
func (h *Handler) DeletePerson(ctx context.Context, request api.DeletePersonRequestObject) (api.DeletePersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	var seen []shared.ID
	if given := request.Params.LinkIds; given != nil {
		for _, id := range *given {
			seen = append(seen, shared.ID(id))
		}
	}
	links, err := h.service.Delete(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), seen)
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.DeletePerson404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.DeletePerson409JSONResponse{Code: api.LinksChanged, Links: linksMessage(links)}, nil
	case err != nil:
		return nil, err
	}
	return api.DeletePerson204Response{}, nil
}

func linksMessage(links genealogy.Links) api.Links {
	// The lists are never nil, because the client expects [] and not null.
	answer := api.Links{People: []api.ListedPerson{}, Parentages: []api.Parentage{}, Unions: []api.Union{}}
	for _, person := range links.People {
		answer.People = append(answer.People, listedPersonMessage(person))
	}
	for _, link := range links.Parentages {
		answer.Parentages = append(answer.Parentages, parentageMessage(link))
	}
	for _, union := range links.Unions {
		answer.Unions = append(answer.Unions, unionMessage(union))
	}
	return answer
}
