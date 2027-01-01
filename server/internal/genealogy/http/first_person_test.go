package http_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// firstPerson is the address of the first person of a tree.
func firstPerson(tree shared.ID) string { return "/api/trees/" + tree.String() + "/first-person" }

func TestKIN026FirstPersonIsGivenAndChosen(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address := firstPerson(s.tree)
	isFirst := func(want string) {
		t.Helper()
		if status, body := ask(handler, http.MethodGet, address, ""); status != http.StatusOK || !sameJSON(t, body, want) {
			t.Errorf("answer = %d %s, want %s", status, body, want)
		}
	}
	isFirst(`{}`)
	for range 2 {
		if status, body := ask(handler, http.MethodPost, s.address(), `{}`); status != http.StatusCreated {
			t.Fatalf("answer = %d %s", status, body)
		}
	}
	one, two := s.people[0].ID, s.people[1].ID
	isFirst(fmt.Sprintf(`{"firstPerson":{"personId":"%s","version":1}}`, one))

	chosen := fmt.Sprintf(`{"personId":"%s","version":2}`, two)
	status, body := ask(handler, http.MethodPut, address, fmt.Sprintf(`{"personId":"%s","version":1}`, two))
	if status != http.StatusOK || !sameJSON(t, body, chosen) {
		t.Errorf("answer = %d %s, want %s", status, body, chosen)
	}
	// MAP-009
	for _, version := range []string{`,"version":1`, `,"version":3`, ``} {
		status, body := ask(handler, http.MethodPut, address, fmt.Sprintf(`{"personId":"%s"%s}`, one, version))
		if status != http.StatusConflict || !sameJSON(t, body, `{"code":"first_person_changed","firstPerson":`+chosen+`}`) {
			t.Errorf("%s answer = %d %s, want the current first person", version, status, body)
		}
	}
	isFirst(`{"firstPerson":` + chosen + `}`)
}

// MAP-003
func TestMAP003HiddenAndMissingTreesGiveTheSameFirstPerson(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	if status, body := ask(owner, http.MethodPost, s.address(), `{}`); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, body)
	}
	// The version is old, but a stranger must not learn that.
	choice := fmt.Sprintf(`{"personId":"%s","version":7}`, s.people[0].ID)
	for _, tt := range []struct {
		name                 string
		handler              http.Handler
		method, target, body string
	}{
		{"missing tree", owner, http.MethodGet, firstPerson(shared.NewID()), ""},
		{"tree of another user", stranger, http.MethodGet, firstPerson(s.tree), ""},
		{"choice in a missing tree", owner, http.MethodPut, firstPerson(shared.NewID()), choice},
		{"choice in a tree of another user", stranger, http.MethodPut, firstPerson(s.tree), choice},
		{"choice of a missing person", owner, http.MethodPut, firstPerson(s.tree), fmt.Sprintf(`{"personId":"%s","version":1}`, shared.NewID())},
	} {
		if status, body := ask(tt.handler, tt.method, tt.target, tt.body); status != http.StatusNotFound || body != `{"code":"not_found"}` {
			t.Errorf("%s = %d %s", tt.name, status, body)
		}
	}
}
