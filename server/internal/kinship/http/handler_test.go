package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/kinship"
	kinshiphttp "github.com/olehmushka/nothlir/server/internal/kinship/http"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// contexts are the other contexts. Only the owner may see the one tree with its one family.
type contexts struct {
	owner, tree shared.ID
	family      kinship.Family
}

func (c contexts) MayRead(_ context.Context, user, tree shared.ID) (bool, error) {
	return user == c.owner && tree == c.tree, nil
}

func (c contexts) Around(_ context.Context, _, _, person shared.ID, _ int) (kinship.Family, error) {
	if person != c.family.People[0].ID {
		return kinship.Family{}, kinship.ErrNotFound
	}
	return c.family, nil
}

type signedIn shared.ID

func (u signedIn) CurrentUser(context.Context) (shared.ID, error) { return shared.ID(u), nil }

func (c contexts) ask(user, tree, person string) (int, string) {
	current := shared.NewID()
	if user == "owner" {
		current = c.owner
	}
	handler := httpserver.NewHandler(nil, nil, nil, kinshiphttp.NewHandler(kinship.NewService(c, c), signedIn(current)), nil)
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, "/api/trees/"+tree+"/people/"+person+"/tree-view", nil))
	return answer.Code, answer.Body.String()
}

func TestTreeViewIsGiven(t *testing.T) {
	ann, bob, leo, birth, union := shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID(), shared.NewID()
	c := contexts{owner: shared.NewID(), tree: shared.NewID(), family: kinship.Family{
		People: []kinship.Person{
			{
				ID: ann, Sex: "female",
				Name:       &kinship.NameForm{Language: "uk", Script: "Cyrl", FullName: "Анна Коваль", GivenName: "Анна", Surname: "Коваль"},
				SecondName: &kinship.NameForm{Language: "en", Script: "Latn", Original: true, FullName: "Ann"},
			},
			{ID: bob}, {ID: leo},
		},
		Parentages: []kinship.Parentage{{ID: birth, Kind: kinship.BirthParent, Child: leo, Parent: ann}},
		Unions:     []kinship.Union{{ID: union, Partners: [2]shared.ID{ann, bob}}},
	}}
	want := strings.NewReplacer("ANN", ann.String(), "BOB", bob.String(), "LEO", leo.String(), "BIRTH", birth.String(), "UNION", union.String()).Replace(
		`{"parentages":[{"childId":"LEO","id":"BIRTH","kind":"birth","parentId":"ANN"}],` +
			`"people":[{"generation":0,"id":"ANN",` +
			`"name":{"fullName":"Анна Коваль","givenName":"Анна","language":"uk","original":false,"script":"Cyrl","surname":"Коваль"},` +
			`"secondName":{"fullName":"Ann","language":"en","original":true,"script":"Latn"},"sex":"female"},` +
			`{"generation":0,"id":"BOB"},{"generation":1,"id":"LEO"}],` +
			`"unions":[{"id":"UNION","partnerIds":["ANN","BOB"]}]}`)
	if status, got := c.ask("owner", c.tree.String(), ann.String()); status != http.StatusOK || got != want {
		t.Errorf("answer = %d %s, want %s", status, got, want)
	}
}

func TestPersonWithoutLinksHasEmptyLists(t *testing.T) {
	ann := shared.NewID()
	c := contexts{owner: shared.NewID(), tree: shared.NewID(), family: kinship.Family{People: []kinship.Person{{ID: ann}}}}
	want := `{"parentages":[],"people":[{"generation":0,"id":"` + ann.String() + `"}],"unions":[]}`
	if status, got := c.ask("owner", c.tree.String(), ann.String()); status != http.StatusOK || got != want {
		t.Errorf("answer = %d %s, want %s", status, got, want)
	}
}

// MAP-003
func TestMAP003HiddenAndMissingThingsGiveTheSameAnswer(t *testing.T) {
	ann := shared.NewID()
	c := contexts{owner: shared.NewID(), tree: shared.NewID(), family: kinship.Family{People: []kinship.Person{{ID: ann}}}}
	tree, missing := c.tree.String(), shared.NewID().String()
	for name, ask := range map[string][3]string{
		"stranger":       {"stranger", tree, ann.String()},
		"missing tree":   {"owner", missing, ann.String()},
		"missing person": {"owner", tree, missing},
	} {
		if status, got := c.ask(ask[0], ask[1], ask[2]); status != http.StatusNotFound || got != `{"code":"not_found"}` {
			t.Errorf("%s: answer = %d %s, want 404 not_found", name, status, got)
		}
	}
	if status, got := c.ask("owner", tree, "wrong"); status != http.StatusBadRequest || got != `{"code":"bad_request"}` {
		t.Errorf("answer = %d %s, want 400 bad_request", status, got)
	}
}
