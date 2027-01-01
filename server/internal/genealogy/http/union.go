package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// AddUnion makes two people a couple, or answers with the code of the refusal. The answer to a second union of the same two
// people holds the existing one.
func (h *Handler) AddUnion(ctx context.Context, request api.AddUnionRequestObject) (api.AddUnionResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	union, err := h.service.AddUnion(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		genealogy.NewUnionValues{Partner: shared.ID(request.Body.PartnerId), Kind: (*string)(request.Body.Kind)})
	switch {
	case errors.Is(err, genealogy.ErrOwnPartner):
		return api.AddUnion422JSONResponse{Code: api.OwnPartner}, nil
	case errors.Is(err, genealogy.ErrUnionKindMalformed):
		return api.AddUnion422JSONResponse{Code: api.UnionKindMalformed}, nil
	case errors.Is(err, genealogy.ErrNotFound):
		return api.AddUnion404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrUnionExists):
		return api.AddUnion409JSONResponse{Code: api.UnionExists, Union: unionMessage(union)}, nil
	case err != nil:
		return nil, err
	}
	return api.AddUnion201JSONResponse(unionMessage(union)), nil
}

// ChangeUnionKind sets, changes or clears the kind of a union, or answers with the code of the refusal. The answer to an
// older kind holds the current union.
func (h *Handler) ChangeUnionKind(ctx context.Context, request api.ChangeUnionKindRequestObject) (api.ChangeUnionKindResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	var seen *genealogy.SeenUnionKind
	if given := request.Body.Seen; given != nil {
		seen = &genealogy.SeenUnionKind{ID: shared.ID(given.Id), Version: given.Version}
	}
	union, err := h.service.ChangeUnionKind(ctx, user, shared.ID(request.TreeId), shared.ID(request.UnionId), seen, (*string)(request.Body.Value))
	switch {
	case errors.Is(err, genealogy.ErrUnionKindMalformed):
		return api.ChangeUnionKind422JSONResponse{Code: api.UnionKindMalformed}, nil
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChangeUnionKind404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.ChangeUnionKind409JSONResponse{Code: api.UnionKindChanged, Union: unionMessage(union)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChangeUnionKind200JSONResponse(unionMessage(union)), nil
}

// DeleteUnion deletes a union, and no person. The answer to an older kind holds the current union.
func (h *Handler) DeleteUnion(ctx context.Context, request api.DeleteUnionRequestObject) (api.DeleteUnionResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	// If only one of the two is given, the other one stays empty. No kind has an empty ID or version, so it is a conflict.
	var seen *genealogy.SeenUnionKind
	if id, version := request.Params.KindId, request.Params.KindVersion; id != nil || version != nil {
		seen = &genealogy.SeenUnionKind{}
		if id != nil {
			seen.ID = shared.ID(*id)
		}
		if version != nil {
			seen.Version = *version
		}
	}
	union, err := h.service.DeleteUnion(ctx, user, shared.ID(request.TreeId), shared.ID(request.UnionId), seen)
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.DeleteUnion404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.DeleteUnion409JSONResponse{Code: api.UnionKindChanged, Union: unionMessage(union)}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteUnion204Response{}, nil
}

func unionMessage(union genealogy.Union) api.Union {
	answer := api.Union{Id: api.ID(union.ID), PartnerIds: []api.ID{api.ID(union.Partners[0]), api.ID(union.Partners[1])}}
	if kind := union.Kind; kind != nil {
		answer.Kind = &api.UnionKind{
			Id:      api.ID(kind.ID),
			Status:  api.ClaimStatus(kind.Status),
			Version: kind.Version,
			Value:   api.UnionKindValue(kind.Value),
		}
	}
	return answer
}
