package http_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// GEN-017, MAP-009
func TestGEN017LinksAreShownAndThenThePersonIsDeleted(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	ann := addSomeone(t, s, handler, "")
	if status, answer := ask(handler, http.MethodPost, s.address(),
		`{"names":[{"type":"birth","forms":[{"language":"uk","original":true,"givenName":"Боб"}]}]}`); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	bob := s.people[1].ID.String()
	address := s.address() + "/" + ann
	wantAnswer(t, handler, http.MethodGet, address+"/links", "", http.StatusOK, `{"people":[],"parentages":[],"unions":[]}`)

	_, link := addLink(t, s, handler, ann, bob, "adoptive")
	if status, answer := ask(handler, http.MethodPost, unionsOf(s, ann), `{"partnerId":"`+bob+`","kind":"marriage"}`); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	links := `{"people":[{"id":"` + bob + `","name":{"language":"uk","script":"Cyrl","original":true,"fullName":"Боб","givenName":"Боб"}}],` +
		`"parentages":[{"id":"` + link + `","status":"open","version":1,"kind":"adoptive","childId":"` + ann + `","parentId":"` + bob + `"}],` +
		`"unions":[` + unionJSON(s.unions[0]) + `]}`
	wantAnswer(t, handler, http.MethodGet, address+"/links", "", http.StatusOK, links)

	conflict := `{"code":"links_changed","links":` + links + `}`
	wantAnswer(t, handler, http.MethodDelete, address, "", http.StatusConflict, conflict)
	wantAnswer(t, handler, http.MethodDelete, address+"?linkIds="+link, "", http.StatusConflict, conflict)
	wantAnswer(t, handler, http.MethodDelete, address+"?linkIds=wrong", "", http.StatusBadRequest, `{"code":"bad_request"}`)
	both := "?linkIds=" + s.unions[0].ID.String() + "&linkIds=" + link
	wantAnswer(t, handler, http.MethodDelete, address+both, "", http.StatusNoContent, "")
	wantAnswer(t, handler, http.MethodDelete, address+both, "", http.StatusNotFound, `{"code":"not_found"}`)
	// Without links, nothing has to be said about them.
	wantAnswer(t, handler, http.MethodDelete, s.address()+"/"+bob, "", http.StatusNoContent, "")
	wantAnswer(t, handler, http.MethodGet, firstPerson(s.tree), "", http.StatusOK, `{}`)
}

// MAP-003
func TestMAP003HiddenAndMissingPeopleGiveTheSameAnswerToADeletion(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	ann := "/" + addSomeone(t, s, owner, "")
	missing := "/" + shared.NewID().String()
	for _, tt := range []struct {
		handler http.Handler
		address string
	}{{stranger, s.address() + ann}, {owner, s.address() + missing}, {owner, "/api/trees" + missing + "/people" + ann}} {
		wantAnswer(t, tt.handler, http.MethodGet, tt.address+"/links", "", http.StatusNotFound, `{"code":"not_found"}`)
		wantAnswer(t, tt.handler, http.MethodGet, tt.address+"/paths", "", http.StatusNotFound, `{"code":"not_found"}`)
		wantAnswer(t, tt.handler, http.MethodPost, tt.address+"/names-and-sex/removal", `{"names":[]}`, http.StatusNotFound, `{"code":"not_found"}`)
		wantAnswer(t, tt.handler, http.MethodDelete, tt.address+"?linkIds="+missing[1:], "", http.StatusNotFound, `{"code":"not_found"}`)
	}
	if len(s.people) != 1 {
		t.Errorf("%d people, want 1", len(s.people))
	}
}

// GEN-025
func TestGEN025ServerSaysIfPeopleLoseTheirPath(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	bob, chen, maya := addSomeone(t, s, handler, ""), addSomeone(t, s, handler, ""), addSomeone(t, s, handler, "")
	addLink(t, s, handler, chen, bob, "birth")
	addLink(t, s, handler, maya, chen, "foster")
	wantAnswer(t, handler, http.MethodGet, s.address()+"/"+chen+"/paths", "", http.StatusOK, `{"afterDeletion":"lost"}`)
	wantAnswer(t, handler, http.MethodGet, s.address()+"/"+maya+"/paths", "", http.StatusOK, `{"afterDeletion":"kept"}`)
}

// GEN-025, MAP-009
func TestGEN025NamesAndSexAreRemovedAsTheUserSawThem(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, name := addOlena(t, s, handler)
	status, body := ask(handler, http.MethodPut, address+"/sex", `{"value":"female"}`)
	if status != http.StatusOK {
		t.Fatalf("answer = %d %s", status, body)
	}
	id, sex := personIn(t, body).ID, idOf(t, personIn(t, body).Sex)
	removal := address + "/names-and-sex/removal"
	// The sex is missing, because it was added after the user looked.
	wantAnswer(t, handler, http.MethodPost, removal, `{"names":[{"id":"`+name+`","version":1}]}`, http.StatusConflict,
		`{"code":"person_changed","person":`+strings.TrimSpace(body)+`}`)
	wantAnswer(t, handler, http.MethodPost, removal, `{"names":"all"}`, http.StatusBadRequest, `{"code":"bad_request"}`)
	empty := `{"id":"` + id + `","version":1,"names":[]}`
	wantAnswer(t, handler, http.MethodPost, removal, `{"names":[{"id":"`+name+`","version":1}],"sex":{"id":"`+sex+`","version":1}}`, http.StatusOK, empty)
	wantAnswer(t, handler, http.MethodGet, address, "", http.StatusOK, empty)
}
