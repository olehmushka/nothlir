package http_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

func relativesOf(s *store, person string) string { return s.address() + "/" + person + "/relatives" }

// GEN-010, GEN-018
func TestGEN010RelativeIsAddedAndGiven(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	ann, bob := addSomeone(t, s, handler, "female"), addSomeone(t, s, handler, "male")
	add := func(body string) string {
		t.Helper()
		status, answer := ask(handler, http.MethodPost, relativesOf(s, ann), body)
		if status != http.StatusCreated {
			t.Fatalf("%s: answer = %d %s", body, status, answer)
		}
		// The answer is the same as the one for the person.
		id := personIn(t, answer).ID
		wantAnswer(t, handler, http.MethodGet, s.address()+"/"+id, "", http.StatusOK, answer)
		return answer
	}
	maya := add(`{"relation":"child","kind":"birth","otherParentId":"` + bob + `","person":{"sex":"female",
		"names":[{"type":"birth","forms":[{"language":"en","original":true,"givenName":"Maya"}]}]}}`)
	if !strings.Contains(maya, `"value":"female"`) || !strings.Contains(maya, `"fullName":"Maya"`) {
		t.Errorf("answer = %s, want the female Maya", maya)
	}
	if len(s.parentages) != 2 || len(s.unions) != 1 {
		t.Errorf("%d links and %d unions, want 2 and 1", len(s.parentages), len(s.unions))
	}
	alice := personIn(t, add(`{"relation":"parent","kind":"adoptive","person":{}}`)).ID
	add(`{"relation":"sibling","sharedParentIds":["` + alice + `"],"person":{}}`)
	if last := s.parentages[len(s.parentages)-1]; len(s.parentages) != 4 || last.Parent.String() != alice || last.Kind != "adoptive" {
		t.Errorf("last of %d links = %+v, want the fourth one to %s", len(s.parentages), last, alice)
	}
	david := addSomeone(t, s, handler, "male")
	if got := personIn(t, add(`{"relation":"partner","personId":"`+david+`"}`)).ID; got != david {
		t.Errorf("partner = %s, want %s", got, david)
	}
	wantAnswer(t, handler, http.MethodPost, relativesOf(s, ann), `{"relation":"partner","personId":"`+david+`"}`, http.StatusConflict,
		`{"code":"union_exists","union":`+unionJSON(s.unions[len(s.unions)-1])+`}`)
}

// MAP-011
func TestMAP011RefusedRelativeHasItsOwnCode(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	ann, alice, olha := addSomeone(t, s, handler, "female"), addSomeone(t, s, handler, "female"), addSomeone(t, s, handler, "")
	if status, answer := link(s, handler, ann, alice, "birth"); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	for _, tt := range []struct{ body, code string }{
		{`{"relation":"wrong","person":{}}`, "relative_malformed"},
		{`{"relation":"partner"}`, "relative_malformed"},
		{`{"relation":"partner","kind":"birth","person":{}}`, "relative_malformed"},
		{`{"relation":"sibling","person":{}}`, "no_shared_parent"},
		{`{"relation":"sibling","sharedParentIds":["` + olha + `"],"person":{}}`, "not_a_parent"},
		{`{"relation":"parent","kind":"birth","person":{"sex":"female"}}`, "second_birth_mother"},
		{`{"relation":"parent","person":{}}`, "parentage_kind_unknown"},
		{`{"relation":"partner","personId":"` + ann + `"}`, "own_partner"},
		{`{"relation":"partner","person":{"sex":"wrong"}}`, "sex_malformed"},
	} {
		wantAnswer(t, handler, http.MethodPost, relativesOf(s, ann), tt.body, http.StatusUnprocessableEntity, `{"code":"`+tt.code+`"}`)
	}
	for _, body := range []string{``, `{"relation":"partner","personId":"wrong"}`} {
		wantAnswer(t, handler, http.MethodPost, relativesOf(s, ann), body, http.StatusBadRequest, `{"code":"bad_request"}`)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingPeopleGiveTheSameAnswerToARelative(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	ann, missing := addSomeone(t, s, owner, ""), shared.NewID().String()
	const notFound = `{"code":"not_found"}`
	wantAnswer(t, stranger, http.MethodPost, relativesOf(s, ann), `{"relation":"wrong"}`, http.StatusNotFound, notFound)
	// The kind is wrong too, but the answer must not depend on it.
	wantAnswer(t, owner, http.MethodPost, relativesOf(s, missing), `{"relation":"child","kind":"wrong","person":{}}`, http.StatusNotFound, notFound)
	wantAnswer(t, owner, http.MethodPost, relativesOf(s, ann), `{"relation":"child","kind":"wrong","personId":"`+missing+`"}`, http.StatusNotFound, notFound)
	wantAnswer(t, owner, http.MethodPost, relativesOf(s, ann), `{"relation":"child","kind":"wrong","otherParentId":"`+missing+`","person":{}}`,
		http.StatusNotFound, notFound)
}
