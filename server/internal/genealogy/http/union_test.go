package http_test

import (
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func unionsOf(s *store, person string) string { return s.address() + "/" + person + "/unions" }

func (s *store) unionAddress(id shared.ID) string {
	return "/api/trees/" + s.tree.String() + "/unions/" + id.String()
}

// unionJSON is the message that the server must send for this union.
func unionJSON(union genealogy.Union) string {
	kind := ""
	if union.Kind != nil {
		kind = `,"kind":{"id":"` + union.Kind.ID.String() + `","status":"open","version":` +
			strconv.FormatInt(union.Kind.Version, 10) + `,"value":"` + string(union.Kind.Value) + `"}`
	}
	return `{"id":"` + union.ID.String() + `","partnerIds":["` + union.Partners[0].String() + `","` + union.Partners[1].String() + `"]` + kind + `}`
}

// addCouple saves a union of two new people, and returns it. An empty kind is left out.
func addCouple(t *testing.T, s *store, handler http.Handler, kind string) genealogy.Union {
	t.Helper()
	ann, antony := addSomeone(t, s, handler, ""), addSomeone(t, s, handler, "")
	body := `{"partnerId":"` + antony + `"}`
	if kind != "" {
		body = `{"partnerId":"` + antony + `","kind":"` + kind + `"}`
	}
	status, answer := ask(handler, http.MethodPost, unionsOf(s, ann), body)
	if status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	union := s.unions[len(s.unions)-1]
	if want := unionJSON(union); !sameJSON(t, answer, want) {
		t.Errorf("answer = %s, want %s", answer, want)
	}
	if !strings.Contains(answer, ann) || !strings.Contains(answer, antony) {
		t.Errorf("answer = %s, want both %s and %s", answer, ann, antony)
	}
	return union
}

// ONT-023
func TestONT023UnionIsAddedOnceWithEachKind(t *testing.T) {
	for _, kind := range []string{"", "marriage", "civil_partnership", "living_together"} {
		t.Run(kind, func(t *testing.T) {
			s := newStore()
			handler := handlerFor(s, s.owner)
			union := addCouple(t, s, handler, kind)
			one, other := union.Partners[0].String(), union.Partners[1].String()
			conflict := `{"code":"union_exists","union":` + unionJSON(union) + `}`
			wantAnswer(t, handler, http.MethodPost, unionsOf(s, one), `{"partnerId":"`+other+`"}`, http.StatusConflict, conflict)
			wantAnswer(t, handler, http.MethodPost, unionsOf(s, other), `{"partnerId":"`+one+`","kind":"marriage"}`, http.StatusConflict, conflict)
		})
	}
}

// MAP-009
func TestMAP009UnionIsChangedAndDeletedOnlyAsTheUserSawIt(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	union := addCouple(t, s, handler, "")
	address := s.unionAddress(union.ID)
	change := func(body string) genealogy.Union {
		t.Helper()
		status, answer := ask(handler, http.MethodPut, address+"/kind", body)
		if want := unionJSON(s.unions[0]); status != http.StatusOK || !sameJSON(t, answer, want) {
			t.Fatalf("%s: answer = %d %s, want %s", body, status, answer, want)
		}
		return s.unions[0]
	}
	conflict := func(method, target, body string) {
		t.Helper()
		wantAnswer(t, handler, method, target, body, http.StatusConflict, `{"code":"union_kind_changed","union":`+unionJSON(s.unions[0])+`}`)
	}
	seen := func(union genealogy.Union) string {
		return `"seen":{"id":"` + union.Kind.ID.String() + `","version":` + strconv.FormatInt(union.Kind.Version, 10) + `}`
	}
	query := func(union genealogy.Union) string {
		return "?kindId=" + union.Kind.ID.String() + "&kindVersion=" + strconv.FormatInt(union.Kind.Version, 10)
	}

	marriage := change(`{"value":"marriage"}`)
	conflict(http.MethodPut, address+"/kind", `{"value":"living_together"}`)
	conflict(http.MethodDelete, address, "")
	partnership := change(`{` + seen(marriage) + `,"value":"civil_partnership"}`)
	conflict(http.MethodPut, address+"/kind", `{`+seen(marriage)+`}`)
	conflict(http.MethodDelete, address+query(marriage), "")
	// A half of what the user saw is never the current kind.
	conflict(http.MethodDelete, address+"?kindId="+partnership.Kind.ID.String(), "")
	conflict(http.MethodDelete, address+"?kindVersion=2", "")
	wantAnswer(t, handler, http.MethodDelete, address+"?kindId=wrong", "", http.StatusBadRequest, `{"code":"bad_request"}`)
	if cleared := change(`{` + seen(partnership) + `}`); cleared.Kind != nil {
		t.Errorf("kind = %+v, want none", cleared.Kind)
	}
	conflict(http.MethodDelete, address+query(partnership), "")
	conflict(http.MethodDelete, address+"?kindVersion=0", "")

	living := change(`{"value":"living_together"}`)
	wantAnswer(t, handler, http.MethodDelete, address+query(living), "", http.StatusNoContent, "")
	wantAnswer(t, handler, http.MethodDelete, address+query(living), "", http.StatusNotFound, `{"code":"not_found"}`)
	if len(s.unions) != 0 || len(s.people) != 2 {
		t.Errorf("%d unions and %d people, want 0 and 2", len(s.unions), len(s.people))
	}
	// A union with a kind that is not known needs nothing more.
	wantAnswer(t, handler, http.MethodDelete, s.unionAddress(addCouple(t, s, handler, "").ID), "", http.StatusNoContent, "")
}

// ONT-031, MAP-011
func TestMAP011RefusedUnionHasItsOwnCode(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	union := addCouple(t, s, handler, "")
	ann, bob := union.Partners[0].String(), addSomeone(t, s, handler, "")
	wantAnswer(t, handler, http.MethodPost, unionsOf(s, ann), `{"partnerId":"`+ann+`"}`, http.StatusUnprocessableEntity, `{"code":"own_partner"}`)
	for _, kind := range []string{"", "not_known", "Marriage"} {
		wantAnswer(t, handler, http.MethodPost, unionsOf(s, ann), `{"partnerId":"`+bob+`","kind":"`+kind+`"}`,
			http.StatusUnprocessableEntity, `{"code":"union_kind_malformed"}`)
		wantAnswer(t, handler, http.MethodPut, s.unionAddress(union.ID)+"/kind", `{"value":"`+kind+`"}`,
			http.StatusUnprocessableEntity, `{"code":"union_kind_malformed"}`)
	}
	wantAnswer(t, handler, http.MethodPost, unionsOf(s, ann), `{"partnerId":"wrong"}`, http.StatusBadRequest, `{"code":"bad_request"}`)
	if len(s.unions) != 1 || s.unions[0].Kind != nil {
		t.Errorf("unions = %+v, want only %+v", s.unions, union)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingUnionsGiveTheSameAnswer(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	union := addCouple(t, s, owner, "")
	ann, bob, missing := union.Partners[0].String(), addSomeone(t, s, owner, ""), shared.NewID()
	for _, tt := range []struct {
		name            string
		handler         http.Handler
		person, partner string
		union           shared.ID
	}{
		{"tree of another user", stranger, ann, bob, union.ID},
		{"missing person and union", owner, missing.String(), bob, missing},
		{"missing partner and union", owner, ann, missing.String(), missing},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The kind is wrong too, but the answer must not depend on it.
			const want = `{"code":"not_found"}`
			wantAnswer(t, tt.handler, http.MethodPost, unionsOf(s, tt.person), `{"partnerId":"`+tt.partner+`","kind":"wrong"}`, http.StatusNotFound, want)
			wantAnswer(t, tt.handler, http.MethodPut, s.unionAddress(tt.union)+"/kind", `{"value":"wrong"}`, http.StatusNotFound, want)
			wantAnswer(t, tt.handler, http.MethodDelete, s.unionAddress(tt.union), "", http.StatusNotFound, want)
		})
	}
}
