package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ListPeople gives a part of the list of people.
func (h *Handler) ListPeople(ctx context.Context, request api.ListPeopleRequestObject) (api.ListPeopleResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	var start string
	if request.Params.NameStart != nil {
		start = *request.Params.NameStart
	}
	// PostgreSQL can't read such a text.
	if !utf8.ValidString(start) || strings.Contains(start, "\x00") {
		return api.ListPeople400JSONResponse{Code: api.BadRequest}, nil
	}
	var after *genealogy.Place
	if request.Params.After != nil {
		place, ok := placeOf(*request.Params.After)
		if !ok {
			return api.ListPeople400JSONResponse{Code: api.BadRequest}, nil
		}
		after = &place
	}
	part, err := h.service.List(ctx, user, shared.ID(request.TreeId), start, after)
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.ListPeople404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	// The list is never nil, because the client expects [] and not null.
	answer := api.ListPeople200JSONResponse{People: make([]api.ListedPerson, 0, len(part.People))}
	for _, person := range part.People {
		answer.People = append(answer.People, listedPersonMessage(person))
	}
	if part.Next != nil {
		next, err := placeText(*part.Next)
		if err != nil {
			return nil, err
		}
		answer.Next = &next
	}
	return answer, nil
}

// placeMessage is a place in the list inside the text that the client sends back.
type placeMessage struct {
	Surname   string `json:"surname,omitempty"`
	GivenName string `json:"givenName,omitempty"`
	Person    string `json:"person"`
}

func placeText(place genealogy.Place) (string, error) {
	text, err := json.Marshal(placeMessage{Surname: place.Surname, GivenName: place.GivenName, Person: place.Person.String()})
	return base64.RawURLEncoding.EncodeToString(text), err
}

// placeOf returns false for a text that does not come from placeText.
func placeOf(text string) (genealogy.Place, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return genealogy.Place{}, false
	}
	var message placeMessage
	if err := json.Unmarshal(decoded, &message); err != nil {
		return genealogy.Place{}, false
	}
	person, err := uuid.Parse(message.Person)
	// PostgreSQL can't read a text with the sign 0.
	if err != nil || strings.Contains(message.Surname+message.GivenName, "\x00") {
		return genealogy.Place{}, false
	}
	return genealogy.Place{Surname: message.Surname, GivenName: message.GivenName, Person: shared.ID(person)}, true
}

func listedPersonMessage(person genealogy.ListedPerson) api.ListedPerson {
	return api.ListedPerson{Id: api.ID(person.ID), Name: formMessage(person.Name), SecondName: formMessage(person.SecondName)}
}

// formMessage returns nil for a form that is not shown.
func formMessage(form *genealogy.Form) *api.NameForm {
	if form == nil {
		return nil
	}
	message := nameFormMessage(*form)
	return &message
}
