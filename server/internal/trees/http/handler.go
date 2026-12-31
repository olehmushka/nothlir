// Package http answers the messages about trees.
package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

// Handler translates between the messages of api/openapi.yaml and the domain.
type Handler struct {
	service *trees.Service
	users   trees.Users
}

// NewHandler returns a handler that asks users who sends each request.
func NewHandler(service *trees.Service, users trees.Users) *Handler {
	return &Handler{service: service, users: users}
}

// ListTrees gives the trees of the user.
func (h *Handler) ListTrees(ctx context.Context, _ api.ListTreesRequestObject) (api.ListTreesResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	list, err := h.service.List(ctx, user)
	if err != nil {
		return nil, err
	}
	// The list is never nil, because the client expects [] and not null.
	answer := api.ListTrees200JSONResponse{Trees: make([]api.Tree, 0, len(list))}
	for _, tree := range list {
		answer.Trees = append(answer.Trees, message(tree))
	}
	return answer, nil
}

// CreateTree saves a new tree, or answers with the code of the refusal.
func (h *Handler) CreateTree(ctx context.Context, request api.CreateTreeRequestObject) (api.CreateTreeResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	body := request.Body
	tree, err := h.service.Create(ctx, user, body.Name, body.MainLanguage, body.SecondLanguage)
	switch {
	case errors.Is(err, trees.ErrNameEmpty):
		return api.CreateTree422JSONResponse{Code: api.TreeNameEmpty}, nil
	case errors.Is(err, trees.ErrLanguageMalformed):
		return api.CreateTree422JSONResponse{Code: api.LanguageMalformed}, nil
	case errors.Is(err, trees.ErrLanguagesEqual):
		return api.CreateTree422JSONResponse{Code: api.LanguagesEqual}, nil
	case err != nil:
		return nil, err
	}
	return api.CreateTree201JSONResponse(message(tree)), nil
}

// GetTree gives one tree of the user.
func (h *Handler) GetTree(ctx context.Context, request api.GetTreeRequestObject) (api.GetTreeResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	tree, err := h.service.Get(ctx, user, shared.ID(request.TreeId))
	if errors.Is(err, trees.ErrNotFound) {
		return api.GetTree404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetTree200JSONResponse(message(tree)), nil
}

func message(tree trees.Tree) api.Tree {
	return api.Tree{
		Id:             api.ID(tree.ID),
		Name:           tree.Name,
		MainLanguage:   string(tree.MainLanguage),
		SecondLanguage: (*string)(tree.SecondLanguage),
	}
}
