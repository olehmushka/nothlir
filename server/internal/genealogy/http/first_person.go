package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// GetFirstPerson says around whom the tree opens. The answer for an empty tree has no first person.
func (h *Handler) GetFirstPerson(ctx context.Context, request api.GetFirstPersonRequestObject) (api.GetFirstPersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	first, err := h.service.FirstPerson(ctx, user, shared.ID(request.TreeId))
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.GetFirstPerson404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	var answer api.GetFirstPerson200JSONResponse
	if first != nil {
		given := firstPersonMessage(*first)
		answer.FirstPerson = &given
	}
	return answer, nil
}

// ChooseFirstPerson makes a person the one around whom the tree opens. The answer to an old version holds the current one.
func (h *Handler) ChooseFirstPerson(ctx context.Context, request api.ChooseFirstPersonRequestObject) (api.ChooseFirstPersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	first, err := h.service.ChooseFirstPerson(ctx, user, shared.ID(request.TreeId), request.Body.Version, shared.ID(request.Body.PersonId))
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChooseFirstPerson404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.ChooseFirstPerson409JSONResponse{Code: api.FirstPersonChanged, FirstPerson: firstPersonMessage(first)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChooseFirstPerson200JSONResponse(firstPersonMessage(first)), nil
}

func firstPersonMessage(first genealogy.FirstPerson) api.FirstPerson {
	return api.FirstPerson{PersonId: api.ID(first.Person), Version: first.Version}
}
