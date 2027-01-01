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

// AddName adds one more name to a person, or answers with the code of the refusal.
func (h *Handler) AddName(ctx context.Context, request api.AddNameRequestObject) (api.AddNameResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	person, err := h.service.AddName(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		nameValues(request.Body.Type, request.Body.Forms))
	if code, refused := refusal(err); refused {
		return api.AddName422JSONResponse{Code: code}, nil
	}
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.AddName404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.AddName201JSONResponse(message(person)), nil
}

// ChangeName replaces a whole name, or answers with the code of the refusal. The answer to an old version holds the
// current name.
func (h *Handler) ChangeName(ctx context.Context, request api.ChangeNameRequestObject) (api.ChangeNameResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	body, id := request.Body, shared.ID(request.NameId)
	person, err := h.service.ChangeName(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), id,
		body.Version, nameValues(body.Type, body.Forms))
	if code, refused := refusal(err); refused {
		return api.ChangeName422JSONResponse{Code: code}, nil
	}
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChangeName404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		// The name is always there, because only a name that exists has another version.
		name, _ := person.Name(id)
		return api.ChangeName409JSONResponse{Code: api.NameChanged, Name: nameMessage(name)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChangeName200JSONResponse(message(person)), nil
}

// DeleteName deletes a name with all its forms. The answer to an old version holds the current name.
func (h *Handler) DeleteName(ctx context.Context, request api.DeleteNameRequestObject) (api.DeleteNameResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	id := shared.ID(request.NameId)
	person, err := h.service.DeleteName(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), id, request.Params.Version)
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.DeleteName404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		// The name is always there, because only a name that exists has another version.
		name, _ := person.Name(id)
		return api.DeleteName409JSONResponse{Code: api.NameChanged, Name: nameMessage(name)}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteName200JSONResponse(message(person)), nil
}

// ChooseMainName makes a name the main one. The answer to an old version holds the current person, because the newer main
// name can be one that the user has not seen.
func (h *Handler) ChooseMainName(ctx context.Context, request api.ChooseMainNameRequestObject) (api.ChooseMainNameResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	person, err := h.service.ChooseMainName(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		request.Body.Version, shared.ID(request.Body.NameId))
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChooseMainName404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.ChooseMainName409JSONResponse{Code: api.MainNameChanged, Person: message(person)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChooseMainName200JSONResponse(message(person)), nil
}

// ChangeSex sets, changes or clears the sex, or answers with the code of the refusal. The answer to an older sex holds
// the current one.
func (h *Handler) ChangeSex(ctx context.Context, request api.ChangeSexRequestObject) (api.ChangeSexResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	var seen *genealogy.SeenSex
	if given := request.Body.Seen; given != nil {
		seen = &genealogy.SeenSex{ID: shared.ID(given.Id), Version: given.Version}
	}
	person, err := h.service.ChangeSex(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId), seen, (*string)(request.Body.Value))
	if code, refused := refusal(err); refused {
		return api.ChangeSex422JSONResponse{Code: code}, nil
	}
	if code, refused := parentageRefusal(err); refused {
		return api.ChangeSex422JSONResponse{Code: code}, nil
	}
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChangeSex404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.ChangeSex409JSONResponse{Code: api.SexChanged, Sex: sexMessage(person.Sex)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChangeSex200JSONResponse(message(person)), nil
}

// AddParentage links a child to a parent, or answers with the code of the refusal.
func (h *Handler) AddParentage(ctx context.Context, request api.AddParentageRequestObject) (api.AddParentageResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	parentage, err := h.service.AddParentage(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		genealogy.NewParentageValues{Parent: shared.ID(request.Body.ParentId), Kind: string(request.Body.Kind)})
	if code, refused := parentageRefusal(err); refused {
		return api.AddParentage422JSONResponse{Code: code}, nil
	}
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.AddParentage404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.AddParentage201JSONResponse(parentageMessage(parentage)), nil
}

// ChangeParentage changes the kind of a link, or answers with the code of the refusal. The answer to an old version holds
// the current link.
func (h *Handler) ChangeParentage(ctx context.Context, request api.ChangeParentageRequestObject) (api.ChangeParentageResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	parentage, err := h.service.ChangeParentage(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		shared.ID(request.ParentageId), request.Body.Version, string(request.Body.Kind))
	if code, refused := parentageRefusal(err); refused {
		return api.ChangeParentage422JSONResponse{Code: code}, nil
	}
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.ChangeParentage404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.ChangeParentage409JSONResponse{Code: api.ParentageChanged, Parentage: parentageMessage(parentage)}, nil
	case err != nil:
		return nil, err
	}
	return api.ChangeParentage200JSONResponse(parentageMessage(parentage)), nil
}

// DeleteParentage deletes a link between two people. The answer to an old version holds the current link.
func (h *Handler) DeleteParentage(ctx context.Context, request api.DeleteParentageRequestObject) (api.DeleteParentageResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	parentage, err := h.service.DeleteParentage(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId),
		shared.ID(request.ParentageId), request.Params.Version)
	switch {
	case errors.Is(err, genealogy.ErrNotFound):
		return api.DeleteParentage404JSONResponse{Code: api.NotFound}, nil
	case errors.Is(err, genealogy.ErrChanged):
		return api.DeleteParentage409JSONResponse{Code: api.ParentageChanged, Parentage: parentageMessage(parentage)}, nil
	case err != nil:
		return nil, err
	}
	return api.DeleteParentage204Response{}, nil
}

// parentageRefusal gives the code for a link, or for a sex of a parent, that breaks a rule.
func parentageRefusal(err error) (code api.ErrorCode, refused bool) {
	switch {
	case errors.Is(err, genealogy.ErrParentageKindUnknown):
		return api.ParentageKindUnknown, true
	case errors.Is(err, genealogy.ErrParentageExists):
		return api.ParentageExists, true
	case errors.Is(err, genealogy.ErrOwnParent):
		return api.OwnParent, true
	case errors.Is(err, genealogy.ErrOwnAncestor):
		return api.OwnAncestor, true
	case errors.Is(err, genealogy.ErrThirdBirthParent):
		return api.ThirdBirthParent, true
	case errors.Is(err, genealogy.ErrThirdGeneticParent):
		return api.ThirdGeneticParent, true
	case errors.Is(err, genealogy.ErrSecondBirthMother):
		return api.SecondBirthMother, true
	case errors.Is(err, genealogy.ErrSecondBirthFather):
		return api.SecondBirthFather, true
	}
	return "", false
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
		person.Names = append(person.Names, nameValues(given.Type, given.Forms))
	}
	return person
}

func nameValues(nameType api.NameType, forms []api.NewNameForm) genealogy.NewNameValues {
	name := genealogy.NewNameValues{Type: string(nameType)}
	for _, form := range forms {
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
	return name
}

func message(person genealogy.Person) api.Person {
	// The list is never nil, because the client expects [] and not null.
	answer := api.Person{Id: api.ID(person.ID), Version: person.Version, Names: make([]api.Name, 0, len(person.Names))}
	for _, name := range person.Names {
		answer.Names = append(answer.Names, nameMessage(name))
	}
	if main, ok := person.MainName(); ok {
		id := api.ID(main.ID)
		answer.MainNameId = &id
	}
	answer.Sex = sexMessage(person.Sex)
	return answer
}

// sexMessage returns nil for an unknown sex, so it is left out of the message.
func sexMessage(sex *genealogy.Sex) *api.Sex {
	if sex == nil {
		return nil
	}
	return &api.Sex{
		Id:      api.ID(sex.ID),
		Status:  api.ClaimStatus(sex.Status),
		Version: sex.Version,
		Value:   api.SexValue(sex.Value),
	}
}

func parentageMessage(parentage genealogy.Parentage) api.Parentage {
	return api.Parentage{
		Id:       api.ID(parentage.ID),
		Status:   api.ClaimStatus(parentage.Status),
		Version:  parentage.Version,
		Kind:     api.ParentageKind(parentage.Kind),
		ChildId:  api.ID(parentage.Child),
		ParentId: api.ID(parentage.Parent),
	}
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
		answer.Forms = append(answer.Forms, nameFormMessage(form))
	}
	return answer
}

func nameFormMessage(form genealogy.Form) api.NameForm {
	return api.NameForm{
		Language:   string(form.Language),
		Script:     string(form.Script),
		Original:   form.Original,
		FullName:   form.FullName,
		GivenName:  optional(form.Parts.GivenName),
		Patronymic: optional(form.Parts.Patronymic),
		Surname:    optional(form.Parts.Surname),
		Prefix:     optional(form.Parts.Prefix),
		Suffix:     optional(form.Parts.Suffix),
	}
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
