package http

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver/api"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ListDeletedPeople gives a part of the list of deleted people.
func (h *Handler) ListDeletedPeople(ctx context.Context, request api.ListDeletedPeopleRequestObject) (api.ListDeletedPeopleResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	var after *genealogy.DeletedPlace
	if request.Params.After != nil {
		place, ok := deletedPlaceOf(*request.Params.After)
		if !ok {
			return api.ListDeletedPeople400JSONResponse{Code: api.BadRequest}, nil
		}
		after = &place
	}
	part, err := h.service.Deleted(ctx, user, shared.ID(request.TreeId), after)
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.ListDeletedPeople404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	// The list is never nil, because the client expects [] and not null.
	answer := api.ListDeletedPeople200JSONResponse{People: make([]api.DeletedPerson, 0, len(part.People))}
	for _, person := range part.People {
		answer.People = append(answer.People, api.DeletedPerson{
			Person: listedPersonMessage(person.ListedPerson), DeletedAt: person.DeletedAt.UTC(),
		})
	}
	if part.Next != nil {
		next, err := deletedPlaceText(*part.Next)
		if err != nil {
			return nil, err
		}
		answer.Next = &next
	}
	return answer, nil
}

// RestorePerson brings back a deleted person. The answer names the links that did not come back.
func (h *Handler) RestorePerson(ctx context.Context, request api.RestorePersonRequestObject) (api.RestorePersonResponseObject, error) {
	user, err := h.users.CurrentUser(ctx)
	if err != nil {
		return nil, err
	}
	restored, err := h.service.Restore(ctx, user, shared.ID(request.TreeId), shared.ID(request.PersonId))
	if errors.Is(err, genealogy.ErrNotFound) {
		return api.RestorePerson404JSONResponse{Code: api.NotFound}, nil
	}
	if err != nil {
		return nil, err
	}
	// The list is never nil, because the client expects [] and not null.
	answer := api.RestorePerson200JSONResponse{Person: message(restored.Person), LostLinks: make([]api.LostLink, 0, len(restored.Lost))}
	for _, link := range restored.Lost {
		reason, ok := parentageRefusal(link.Reason)
		if !ok {
			return nil, fmt.Errorf("no code for the reason of a lost link: %w", link.Reason)
		}
		answer.LostLinks = append(answer.LostLinks, api.LostLink{
			Parentage: parentageMessage(link.Parentage), Person: listedPersonMessage(link.Other), Reason: reason,
		})
	}
	return answer, nil
}

// deletedPlaceMessage is a place in the list of deleted people inside the text that the client sends back.
type deletedPlaceMessage struct {
	DeletedAt time.Time `json:"deletedAt"`
	Person    string    `json:"person"`
}

func deletedPlaceText(place genealogy.DeletedPlace) (string, error) {
	text, err := json.Marshal(deletedPlaceMessage{DeletedAt: place.DeletedAt.UTC(), Person: place.Person.String()})
	return base64.RawURLEncoding.EncodeToString(text), err
}

// deletedPlaceOf returns false for a text that does not come from deletedPlaceText.
func deletedPlaceOf(text string) (genealogy.DeletedPlace, bool) {
	decoded, err := base64.RawURLEncoding.DecodeString(text)
	if err != nil {
		return genealogy.DeletedPlace{}, false
	}
	var message deletedPlaceMessage
	if err := json.Unmarshal(decoded, &message); err != nil || message.DeletedAt.IsZero() {
		return genealogy.DeletedPlace{}, false
	}
	person, err := uuid.Parse(message.Person)
	return genealogy.DeletedPlace{DeletedAt: message.DeletedAt, Person: shared.ID(person)}, err == nil
}
