package http_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// addSomeone saves a person with this sex, and returns their ID. An empty text leaves the sex out.
func addSomeone(t *testing.T, s *store, handler http.Handler, sex string) string {
	t.Helper()
	body := `{}`
	if sex != "" {
		body = `{"sex":"` + sex + `"}`
	}
	status, answer := ask(handler, http.MethodPost, s.address(), body)
	if status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	return personIn(t, answer).ID
}

func link(s *store, handler http.Handler, child, parent, kind string) (int, string) {
	return ask(handler, http.MethodPost, s.address()+"/"+child+"/parentages", `{"parentId":"`+parent+`","kind":"`+kind+`"}`)
}

func TestONT020ParentageIsAdded(t *testing.T) {
	for _, kind := range []string{"birth", "genetic", "adoptive", "foster", "step", "guardian", "other"} {
		t.Run(kind, func(t *testing.T) {
			s := newStore()
			handler := handlerFor(s, s.owner)
			ann, bob := addSomeone(t, s, handler, "female"), addSomeone(t, s, handler, "male")
			status, body := link(s, handler, ann, bob, kind)
			if status != http.StatusCreated || len(s.parentages) != 1 {
				t.Fatalf("answer = %d %s", status, body)
			}
			want := `{"id":"` + s.parentages[0].ID.String() + `","status":"open","version":1,"kind":"` + kind +
				`","childId":"` + ann + `","parentId":"` + bob + `"}`
			if !sameJSON(t, body, want) {
				t.Errorf("answer = %s, want %s", body, want)
			}
		})
	}
}

// MAP-011
func TestMAP011RefusedParentageHasItsOwnCode(t *testing.T) {
	// Each link is the number of the child, the number of the parent and the kind. The last link is the refused one.
	type step struct {
		child, parent int
		kind          string
	}
	for _, tt := range []struct {
		code  string
		sexes []string
		links []step
	}{
		{"parentage_kind_unknown", []string{"", ""}, []step{{0, 1, "wrong"}}},
		{"parentage_exists", []string{"", ""}, []step{{0, 1, "birth"}, {0, 1, "birth"}}},
		{"own_parent", []string{""}, []step{{0, 0, "step"}}},
		{"own_ancestor", []string{"", ""}, []step{{0, 1, "birth"}, {1, 0, "genetic"}}},
		{"third_birth_parent", []string{"", "", "", ""}, []step{{0, 1, "birth"}, {0, 2, "birth"}, {0, 3, "birth"}}},
		{"third_genetic_parent", []string{"", "", "", ""}, []step{{0, 1, "genetic"}, {0, 2, "genetic"}, {0, 3, "genetic"}}},
		{"second_birth_mother", []string{"", "female", "female"}, []step{{0, 1, "birth"}, {0, 2, "birth"}}},
		{"second_birth_father", []string{"", "male", "male"}, []step{{0, 1, "birth"}, {0, 2, "birth"}}},
	} {
		t.Run(tt.code, func(t *testing.T) {
			s := newStore()
			handler := handlerFor(s, s.owner)
			var people []string
			for _, sex := range tt.sexes {
				people = append(people, addSomeone(t, s, handler, sex))
			}
			last := len(tt.links) - 1
			for _, l := range tt.links[:last] {
				if status, body := link(s, handler, people[l.child], people[l.parent], l.kind); status != http.StatusCreated {
					t.Fatalf("answer = %d %s", status, body)
				}
			}
			l := tt.links[last]
			status, body := link(s, handler, people[l.child], people[l.parent], l.kind)
			if want := `{"code":"` + tt.code + `"}`; status != http.StatusUnprocessableEntity || body != want {
				t.Errorf("answer = %d %s, want %s", status, body, want)
			}
			if len(s.parentages) != last {
				t.Errorf("%d links, want %d", len(s.parentages), last)
			}
		})
	}
}

// MAP-003
func TestMAP003HiddenAndMissingPeopleGiveTheSameAnswerToALink(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	ann, bob, missing := addSomeone(t, s, owner, ""), addSomeone(t, s, owner, ""), shared.NewID().String()
	for _, tt := range []struct {
		name          string
		handler       http.Handler
		child, parent string
	}{
		{"missing child", owner, missing, bob},
		{"missing parent", owner, ann, missing},
		{"missing person as their own parent", owner, missing, missing},
		{"tree of another user", stranger, ann, bob},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The kind is wrong too, but the answer must not depend on it.
			if status, body := link(s, tt.handler, tt.child, tt.parent, "wrong"); status != http.StatusNotFound || body != `{"code":"not_found"}` {
				t.Errorf("answer = %d %s", status, body)
			}
		})
	}
	for _, body := range []string{``, `{"parentId":"wrong","kind":"birth"}`} {
		if status, answer := ask(owner, http.MethodPost, s.address()+"/"+ann+"/parentages", body); status != http.StatusBadRequest || !strings.Contains(answer, "bad_request") {
			t.Errorf("%s: answer = %d %s", body, status, answer)
		}
	}
}
