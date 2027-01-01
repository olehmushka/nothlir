package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// AddRelative adds a relative of a person with all links, or answers with the code of the refusal. The answer for a partner
// who already has a union with the person holds this union.
func (h *Handler) AddRelative(ctx context.Context, request api.AddRelativeRequestObject) (api.AddRelativeResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	added, err := h.service.AddRelative(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), relativeValues(*request.Body))
	if code, refused := relativeRefusal(err); refused {
		return api.AddRelative422JSONResponse{Code: code}, nil
	}
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.AddRelative404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrUnionExists):
		return api.AddRelative409JSONResponse{Code: api.UnionExists, Union: unionMessage(added.Union)}, nil
	case err != nil:
		return nil, err
	}
	return api.AddRelative201JSONResponse(message(added.Person)), nil
}

// relativeRefusal gives the code for a relative who breaks a rule of the relative, the person or the links.
func relativeRefusal(err error) (code api.ErrorCode, refused bool) {
	switch {
	case errors.Is(err, genealogy.ErrRelativeMalformed):
		return api.RelativeMalformed, true
	case errors.Is(err, genealogy.ErrNoSharedParent):
		return api.NoSharedParent, true
	case errors.Is(err, genealogy.ErrNotAParent):
		return api.NotAParent, true
	case errors.Is(err, genealogy.ErrOwnPartner):
		return api.OwnPartner, true
	}
	if code, refused := parentageRefusal(err); refused {
		return code, true
	}
	return refusal(err)
}

func relativeValues(body api.NewRelative) genealogy.NewRelativeValues {
	relative := genealogy.NewRelativeValues{
		Relation:    string(body.Relation),
		Existing:    (*shared.ID)(body.PersonId),
		OtherParent: (*shared.ID)(body.OtherParentId),
	}
	if body.Person != nil {
		person := values(*body.Person)
		relative.New = &person
	}
	if body.Kind != nil {
		relative.Kind = string(*body.Kind)
	}
	if body.SharedParentIds != nil {
		for _, id := range *body.SharedParentIds {
			relative.SharedParents = append(relative.SharedParents, shared.ID(id))
		}
	}
	return relative
}
