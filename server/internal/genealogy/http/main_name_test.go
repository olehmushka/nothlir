package http_test

import (
	"net/http"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// addMarried adds a second name to the person from addOlena. It returns the changed person and the ID of the new name.
func addMarried(t *testing.T, handler http.Handler, address string) (body, name string) {
	t.Helper()
	status, body := ask(handler, http.MethodPost, address+"/names",
		`{"type":"married","forms":[{"language":"en","original":true,"fullName":"Olena Bondar"}]}`)
	if status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, body)
	}
	return body, idOf(t, personIn(t, body).Names[1])
}

func TestGEN015MainNameIsChosenAndOldChoiceIsRefused(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, birth := addOlena(t, s, handler)
	_, married := addMarried(t, handler, address)
	status, chosen := ask(handler, http.MethodPut, address+"/main-name", `{"version":1,"nameId":"`+married+`"}`)
	if person := personIn(t, chosen); status != http.StatusOK || person.MainNameID != married || person.Version != 2 {
		t.Fatalf("answer = %d %s, want the married name as the main one and the version 2", status, chosen)
	}
	// MAP-009
	for _, version := range []string{`"version":1,`, `"version":3,`, ``} {
		status, body := ask(handler, http.MethodPut, address+"/main-name", `{`+version+`"nameId":"`+birth+`"}`)
		if status != http.StatusConflict || !sameJSON(t, body, `{"code":"main_name_changed","person":`+chosen+`}`) {
			t.Errorf("%s answer = %d %s, want the newer person", version, status, body)
		}
	}
	isGiven(t, handler, address, chosen)
}

func TestGEN040NamesAreDeletedAndOldDeleteIsRefused(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, birth := addOlena(t, s, handler)
	before, married := addMarried(t, handler, address)
	// MAP-009
	status, body := ask(handler, http.MethodDelete, address+"/names/"+birth+"?version=2", "")
	want := `{"code":"name_changed","name":` + string(personIn(t, before).Names[0]) + `}`
	if status != http.StatusConflict || !sameJSON(t, body, want) {
		t.Errorf("answer = %d %s, want %s", status, body, want)
	}
	isGiven(t, handler, address, before)

	status, body = ask(handler, http.MethodDelete, address+"/names/"+birth+"?version=1", "")
	if person := personIn(t, body); status != http.StatusOK || len(person.Names) != 1 || person.MainNameID != married {
		t.Errorf("answer = %d %s, want only the married name", status, body)
	}
	status, body = ask(handler, http.MethodDelete, address+"/names/"+married+"?version=1", "")
	if want := `{"id":"` + personIn(t, before).ID + `","version":1,"names":[]}`; status != http.StatusOK || !sameJSON(t, body, want) {
		t.Errorf("answer = %d %s, want %s", status, body, want)
	}
	isGiven(t, handler, address, body)
}

func TestMAP011RefusedChoiceOrDeleteHasACode(t *testing.T) {
	s := newStore()
	handler, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	address, name := addOlena(t, s, handler)
	_, before := ask(handler, http.MethodGet, address, "")
	unknown := shared.NewID().String()
	for _, tt := range []struct {
		about                string
		handler              http.Handler
		method, target, body string
		status               int
		code                 string
	}{
		{"choice of an unknown name", handler, http.MethodPut, "/main-name", `{"version":1,"nameId":"` + unknown + `"}`, http.StatusNotFound, "not_found"},
		{"choice without a body", handler, http.MethodPut, "/main-name", ``, http.StatusBadRequest, "bad_request"},
		{"delete of an unknown name", handler, http.MethodDelete, "/names/" + unknown + "?version=1", ``, http.StatusNotFound, "not_found"},
		{"delete without a version", handler, http.MethodDelete, "/names/" + name, ``, http.StatusBadRequest, "bad_request"},
		// MAP-003: the versions are old too, but a stranger must not learn that.
		{"choice by a stranger", stranger, http.MethodPut, "/main-name", `{"version":7,"nameId":"` + name + `"}`, http.StatusNotFound, "not_found"},
		{"delete by a stranger", stranger, http.MethodDelete, "/names/" + name + "?version=7", ``, http.StatusNotFound, "not_found"},
	} {
		status, body := ask(tt.handler, tt.method, address+tt.target, tt.body)
		if want := `{"code":"` + tt.code + `"}`; status != tt.status || body != want {
			t.Errorf("%s = %d %s, want %d %s", tt.about, status, body, tt.status, want)
		}
	}
	isGiven(t, handler, address, before)
}
