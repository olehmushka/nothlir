package http_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func deletedPeople(s *store) string { return "/api/trees/" + s.tree.String() + "/deleted-people" }

// GEN-026, ONT-021
func TestGEN026DeletedPersonIsListedAndRestored(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	wantAnswer(t, handler, http.MethodGet, deletedPeople(s), "", http.StatusOK, `{"people":[]}`)
	address, _ := addOlena(t, s, handler)
	_, person := ask(handler, http.MethodGet, address, "")
	olena := personIn(t, person).ID
	ann := addSomeone(t, s, handler, "")
	_, link := addLink(t, s, handler, ann, olena, "birth")
	wantAnswer(t, handler, http.MethodDelete, address+"?linkIds="+link, "", http.StatusNoContent, "")

	status, body := ask(handler, http.MethodGet, deletedPeople(s), "")
	var list struct {
		People []struct {
			Person    struct{ ID string }
			DeletedAt string
		}
		Next *string
	}
	if err := json.Unmarshal([]byte(body), &list); status != http.StatusOK || err != nil || list.Next != nil ||
		len(list.People) != 1 || list.People[0].Person.ID != olena || list.People[0].DeletedAt != "2027-01-01T10:00:00.000001Z" {
		t.Errorf("deleted people = %d %s", status, body)
	}

	// Ann gets two other birth parents.
	addLink(t, s, handler, ann, addSomeone(t, s, handler, ""), "birth")
	addLink(t, s, handler, ann, addSomeone(t, s, handler, ""), "birth")
	restoration := deletedPeople(s) + "/" + olena + "/restoration"
	wantAnswer(t, handler, http.MethodPost, restoration, "", http.StatusOK, `{"person":`+strings.TrimSpace(person)+`,"lostLinks":[{`+
		`"parentage":{"id":"`+link+`","status":"open","version":1,"kind":"birth","childId":"`+ann+`","parentId":"`+olena+`"},`+
		`"person":{"id":"`+ann+`"},"reason":"third_birth_parent"}]}`)
	wantAnswer(t, handler, http.MethodGet, address, "", http.StatusOK, person)
	wantAnswer(t, handler, http.MethodPost, restoration, "", http.StatusNotFound, `{"code":"not_found"}`)

	wantAnswer(t, handler, http.MethodDelete, address, "", http.StatusNoContent, "")
	wantAnswer(t, handler, http.MethodPost, restoration, "", http.StatusOK, `{"person":`+strings.TrimSpace(person)+`,"lostLinks":[]}`)
}

// GEN-026
func TestGEN026NextPartOfDeletedPeopleIsGiven(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	for range genealogy.ListPartSize + 1 {
		wantAnswer(t, handler, http.MethodDelete, s.address()+"/"+addSomeone(t, s, handler, ""), "", http.StatusNoContent, "")
	}
	seen := map[string]bool{}
	read := func(target string, count int) *string {
		t.Helper()
		status, body := ask(handler, http.MethodGet, target, "")
		var part struct {
			People []struct{ Person struct{ ID string } }
			Next   *string
		}
		if err := json.Unmarshal([]byte(body), &part); status != http.StatusOK || err != nil || len(part.People) != count {
			t.Fatalf("part = %d %s, want %d people", status, body, count)
		}
		for _, entry := range part.People {
			seen[entry.Person.ID] = true
		}
		return part.Next
	}
	next := read(deletedPeople(s), genealogy.ListPartSize)
	if next == nil {
		t.Fatal("the first part has no next one")
	}
	if last := read(deletedPeople(s)+"?after="+url.QueryEscape(*next), 1); last != nil {
		t.Errorf("the last part has a next one: %s", *last)
	}
	if len(seen) != genealogy.ListPartSize+1 {
		t.Errorf("%d different people", len(seen))
	}
}

func TestMalformedPlaceInTheListOfDeletedPeopleIsRefused(t *testing.T) {
	s := newStore()
	id := shared.NewID().String()
	for _, after := range []string{
		"", "%", "AAAA",
		base64.RawURLEncoding.EncodeToString([]byte(`{}`)),
		base64.RawURLEncoding.EncodeToString([]byte(`{"person":"` + id + `"}`)),
		base64.RawURLEncoding.EncodeToString([]byte(`{"deletedAt":"yesterday","person":"` + id + `"}`)),
		base64.RawURLEncoding.EncodeToString([]byte(`{"deletedAt":"2027-01-01T10:00:00Z","person":"1"}`)),
	} {
		wantAnswer(t, handlerFor(s, s.owner), http.MethodGet, deletedPeople(s)+"?after="+url.QueryEscape(after), "",
			http.StatusBadRequest, `{"code":"bad_request"}`)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingPeopleGiveTheSameAnswerToARestoration(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	ann, bob := addSomeone(t, s, owner, ""), addSomeone(t, s, owner, "")
	wantAnswer(t, owner, http.MethodDelete, s.address()+"/"+bob, "", http.StatusNoContent, "")
	missing := shared.NewID().String()
	missingTree := "/api/trees/" + missing + "/deleted-people"
	for _, tt := range []struct {
		handler         http.Handler
		method, address string
	}{
		{owner, http.MethodPost, deletedPeople(s) + "/" + ann + "/restoration"},
		{owner, http.MethodPost, deletedPeople(s) + "/" + missing + "/restoration"},
		{owner, http.MethodPost, missingTree + "/" + bob + "/restoration"},
		{stranger, http.MethodPost, deletedPeople(s) + "/" + bob + "/restoration"},
		{owner, http.MethodGet, missingTree},
		{stranger, http.MethodGet, deletedPeople(s)},
	} {
		wantAnswer(t, tt.handler, tt.method, tt.address, "", http.StatusNotFound, `{"code":"not_found"}`)
	}
}
