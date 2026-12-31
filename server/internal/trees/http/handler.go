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
	if code, refused := refusal(err); refused {
		return api.CreateTree422JSONResponse{Code: code}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.CreateTree201JSONResponse(message(tree)), nil
}

// ChangeTree saves the new values, or answers with the code of the refusal. The answer to an old version holds the
// current tree.
func (h *Handler) ChangeTree(ctx context.Context, request api.ChangeTreeRequestObject) (api.ChangeTreeResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	body := request.Body
	tree, err := h.service.Change(ctx, user, shared.ID(request.TreeId), body.Version, body.Name, body.MainLanguage, body.SecondLanguage)
	if code, refused := refusal(err); refused {
		return api.ChangeTree422JSONResponse{Code: code}, nil
	}
	switch {
	case errors.Is(err, trees.ErrNotFound):
		return api.ChangeTree404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, trees.ErrChanged):
		return api.ChangeTree409JSONResponse{Code: api.TreeChanged, Tree: message(tree)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChangeTree200JSONResponse(message(tree)), nil
}

// refusal gives the code for values that a tree can't have.
func refusal(err error) (code api.ErrorCode, refused bool) {
	switch {
	case errors.Is(err, trees.ErrNameEmpty):
		return api.TreeNameEmpty, true
	case errors.Is(err, trees.ErrLanguageMalformed):
		return api.LanguageMalformed, true
	case errors.Is(err, trees.ErrLanguagesEqual):
		return api.LanguagesEqual, true
	}
	return "", false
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
		Version:        tree.Version,
		Name:           tree.Name,
		MainLanguage:   string(tree.MainLanguage),
		SecondLanguage: (*string)(tree.SecondLanguage),
	}
}
