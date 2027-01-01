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

// GetPaths says if others lose their path to each other when the person is deleted.
func (h *Handler) GetPaths(ctx context.Context, request api.GetPathsRequestObject) (api.GetPathsResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	paths, err := h.service.Paths(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.GetPaths404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetPaths200JSONResponse{AfterDeletion: api.PathsAfterDeletion(paths)}, nil
}

// RemoveNamesAndSex removes all names and the sex, and keeps the person. The answer to old claims holds the current person.
func (h *Handler) RemoveNamesAndSex(ctx context.Context, request api.RemoveNamesAndSexRequestObject) (api.RemoveNamesAndSexResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	seen := genealogy.SeenClaims{Names: make(map[shared.ID]int64, len(request.Body.Names))}
	for _, name := range request.Body.Names {
		seen.Names[shared.ID(name.Id)] = name.Version
	}
	if given := request.Body.Sex; given != nil {
		seen.Sex = &genealogy.SeenSex{ID: shared.ID(given.Id), Version: given.Version}
	}
	person, err := h.service.RemoveNamesAndSex(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), seen)
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.RemoveNamesAndSex404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.RemoveNamesAndSex409JSONResponse{Code: api.PersonChanged, Person: message(person)}, nil
	case err != nil:
		return nil, err
	}
	return api.RemoveNamesAndSex200JSONResponse(message(person)), nil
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
