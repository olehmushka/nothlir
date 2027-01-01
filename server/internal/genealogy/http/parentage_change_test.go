package http_test

import (
	"net/http"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// addLink saves a link, and returns its address and its ID.
func addLink(t *testing.T, s *store, handler http.Handler, child, parent, kind string) (address, id string) {
	t.Helper()
	status, body := link(s, handler, child, parent, kind)
	if status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, body)
	}
	id = idOf(t, []byte(body))
	return s.address() + "/" + child + "/parentages/" + id, id
}

// wantAnswer fails the test if the server gives another answer. An empty text means an answer without a body.
func wantAnswer(t *testing.T, handler http.Handler, method, target, body string, status int, want string) {
	t.Helper()
	got, answer := ask(handler, method, target, body)
	if got != status || answer != want && !(answer != "" && want != "" && sameJSON(t, answer, want)) {
		t.Errorf("%s %s = %d %s, want %d %s", method, body, got, answer, status, want)
	}
}

// ONT-020, MAP-009
func TestMAP009ParentageIsChangedAndDeletedOnlyWithTheCurrentVersion(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	ann, bob := addSomeone(t, s, handler, ""), addSomeone(t, s, handler, "")
	address, id := addLink(t, s, handler, ann, bob, "adoptive")
	foster := `{"id":"` + id + `","status":"open","version":2,"kind":"foster","childId":"` + ann + `","parentId":"` + bob + `"}`
	conflict := `{"code":"parentage_changed","parentage":` + foster + `}`

	wantAnswer(t, handler, http.MethodPut, address, `{"version":1,"kind":"foster"}`, http.StatusOK, foster)
	wantAnswer(t, handler, http.MethodPut, address, `{"version":1,"kind":"step"}`, http.StatusConflict, conflict)
	wantAnswer(t, handler, http.MethodDelete, address+"?version=1", "", http.StatusConflict, conflict)
	wantAnswer(t, handler, http.MethodDelete, address, "", http.StatusBadRequest, `{"code":"bad_request"}`)
	wantAnswer(t, handler, http.MethodDelete, address+"?version=2", "", http.StatusNoContent, "")
	wantAnswer(t, handler, http.MethodDelete, address+"?version=2", "", http.StatusNotFound, `{"code":"not_found"}`)
	if len(s.parentages) != 0 || len(s.people) != 2 {
		t.Errorf("%d links and %d people, want 0 and 2", len(s.parentages), len(s.people))
	}
}

// MAP-011
func TestMAP011RefusedChangeOfAParentageHasItsOwnCode(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	ann, alice, olena := addSomeone(t, s, handler, ""), addSomeone(t, s, handler, "female"), addSomeone(t, s, handler, "female")
	addLink(t, s, handler, ann, alice, "birth")
	address, _ := addLink(t, s, handler, ann, olena, "adoptive")
	for kind, code := range map[string]string{"birth": "second_birth_mother", "wrong": "parentage_kind_unknown"} {
		wantAnswer(t, handler, http.MethodPut, address, `{"version":1,"kind":"`+kind+`"}`, http.StatusUnprocessableEntity, `{"code":"`+code+`"}`)
	}
}

// ONT-021, MAP-011
func TestONT021RefusedChangeOfSexHasItsOwnCode(t *testing.T) {
	for sex, code := range map[string]string{"female": "second_birth_mother", "male": "second_birth_father"} {
		s := newStore()
		handler := handlerFor(s, s.owner)
		child, first, second := addSomeone(t, s, handler, ""), addSomeone(t, s, handler, sex), addSomeone(t, s, handler, "")
		addLink(t, s, handler, child, first, "birth")
		addLink(t, s, handler, child, second, "birth")
		wantAnswer(t, handler, http.MethodPut, s.address()+"/"+second+"/sex", `{"value":"`+sex+`"}`,
			http.StatusUnprocessableEntity, `{"code":"`+code+`"}`)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingParentagesGiveTheSameAnswer(t *testing.T) {
	s := newStore()
	owner := handlerFor(s, s.owner)
	ann, bob := addSomeone(t, s, owner, ""), addSomeone(t, s, owner, "")
	address, id := addLink(t, s, owner, ann, bob, "adoptive")
	for _, tt := range []struct {
		name    string
		handler http.Handler
		target  string
	}{
		{"stranger", handlerFor(s, shared.NewID()), address},
		{"missing link", owner, s.address() + "/" + ann + "/parentages/" + shared.NewID().String()},
		{"link of another child", owner, s.address() + "/" + bob + "/parentages/" + id},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wantAnswer(t, tt.handler, http.MethodPut, tt.target, `{"version":1,"kind":"wrong"}`, http.StatusNotFound, `{"code":"not_found"}`)
			wantAnswer(t, tt.handler, http.MethodDelete, tt.target+"?version=1", "", http.StatusNotFound, `{"code":"not_found"}`)
		})
	}
}
