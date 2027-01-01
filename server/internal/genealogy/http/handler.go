// Package http answers the messages about people.
package http

import (
	"context"
	"errors"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// Users knows who sends the request.
type Users interface {
	CurrentUser(ctx context.Context) (shared.ID, error)
}

// Handler translates between the messages of api/openapi.yaml and the domain.
type Handler struct {
	service *genealogy.Service
	users   Users
}

// NewHandler returns a handler that asks users who sends each request.
func NewHandler(service *genealogy.Service, users Users) *Handler {
	return &Handler{service: service, users: users}
}

// AddPerson saves a new person, or answers with the code of the refusal.
func (h *Handler) AddPerson(ctx context.Context, request api.AddPersonRequestObject) (api.AddPersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	person, err := h.service.Add(ctx, user, shared.ID(request.TreeId), values(*request.Body))
	if code, refused := refusal(err); refused {
		return api.AddPerson422JSONResponse{Code: code}, nil
	}
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.AddPerson404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.AddPerson201JSONResponse(message(person)), nil
}

// GetPerson gives one person with all their claims.
func (h *Handler) GetPerson(ctx context.Context, request api.GetPersonRequestObject) (api.GetPersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	person, err := h.service.Get(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.GetPerson404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.GetPerson200JSONResponse(message(person)), nil
}

// refusal gives the code for values that a person can't have.
func refusal(err error) (code api.ErrorCode, refused bool) {
	switch {
	case errors.Is(err, genealogy.ErrNameTypeUnknown):
		return api.NameTypeUnknown, true
	case errors.Is(err, genealogy.ErrNoForm):
		return api.NameWithoutForm, true
	case errors.Is(err, genealogy.ErrNotOneOriginal):
		return api.NameNotOneOriginal, true
	case errors.Is(err, genealogy.ErrFormEmpty):
		return api.NameFormEmpty, true
	case errors.Is(err, genealogy.ErrLanguageMalformed):
		return api.LanguageMalformed, true
	case errors.Is(err, genealogy.ErrSexMalformed):
		return api.SexMalformed, true
	}
	return "", false
}

func values(body api.NewPerson) genealogy.NewPersonValues {
	person := genealogy.NewPersonValues{Sex: (*string)(body.Sex)}
	if body.Names == nil {
		return person
	}
	for _, given := range *body.Names {
		name := genealogy.NewNameValues{Type: string(given.Type)}
		for _, form := range given.Forms {
			name.Forms = append(name.Forms, genealogy.NewForm{
				Language: form.Language,
				FullName: text(form.FullName),
				Parts: genealogy.Parts{
					GivenName:  text(form.GivenName),
					Patronymic: text(form.Patronymic),
					Surname:    text(form.Surname),
					Prefix:     text(form.Prefix),
					Suffix:     text(form.Suffix),
				},
				Original: form.Original,
			})
		}
		person.Names = append(person.Names, name)
	}
	return person
}

func message(person genealogy.Person) api.Person {
	// The list is never nil, because the client expects [] and not null.
	answer := api.Person{Id: api.ID(person.ID), Names: make([]api.Name, 0, len(person.Names))}
	for _, name := range person.Names {
		answer.Names = append(answer.Names, nameMessage(name))
	}
	if main, ok := person.MainName(); ok {
		id := api.ID(main.ID)
		answer.MainNameId = &id
	}
	if sex := person.Sex; sex != nil {
		answer.Sex = &api.Sex{
			Id:      api.ID(sex.ID),
			Status:  api.ClaimStatus(sex.Status),
			Version: sex.Version,
			Value:   api.SexValue(sex.Value),
		}
	}
	return answer
}

func nameMessage(name genealogy.Name) api.Name {
	answer := api.Name{
		Id:      api.ID(name.ID),
		Status:  api.ClaimStatus(name.Status),
		Version: name.Version,
		Type:    api.NameType(name.Type),
		Forms:   make([]api.NameForm, 0, len(name.Forms)),
	}
	for _, form := range name.Forms {
		answer.Forms = append(answer.Forms, api.NameForm{
			Language:   string(form.Language),
			Script:     string(form.Script),
			Original:   form.Original,
			FullName:   form.FullName,
			GivenName:  optional(form.Parts.GivenName),
			Patronymic: optional(form.Parts.Patronymic),
			Surname:    optional(form.Parts.Surname),
			Prefix:     optional(form.Parts.Prefix),
			Suffix:     optional(form.Parts.Suffix),
		})
	}
	return answer
}

// text returns an empty text for a value that was left out.
func text(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// optional leaves an empty text out of the message.
func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
