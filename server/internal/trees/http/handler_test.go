package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	treeshttp "github.com/olehmushka/nothlir/server/internal/trees/http"
)

type store struct{ trees []trees.Tree }

func (s *store) Add(_ context.Context, tree trees.Tree) error {
	s.trees = append(s.trees, tree)
	return nil
}

func (s *store) Tree(_ context.Context, id shared.ID) (trees.Tree, error) {
	for _, tree := range s.trees {
		if tree.ID == id {
			return tree, nil
		}
	}
	return trees.Tree{}, trees.ErrNotFound
}

func (s *store) TreesOf(_ context.Context, user shared.ID) ([]trees.Tree, error) {
	var list []trees.Tree
	for _, tree := range s.trees {
		if tree.Owner == user {
			list = append(list, tree)
		}
	}
	return list, nil
}

func (s *store) TreeForChange(ctx context.Context, id shared.ID) (trees.Tree, error) {
	return s.Tree(ctx, id)
}

func (s *store) Save(_ context.Context, changed trees.Tree) error {
	for i, tree := range s.trees {
		if tree.ID == changed.ID {
			s.trees[i] = changed
		}
	}
	return nil
}

func (s *store) Record(context.Context, trees.Change) error { return nil }

func (s *store) InTransaction(ctx context.Context, work func(context.Context) error) error {
	return work(ctx)
}

type signedIn shared.ID

func (u signedIn) CurrentUser(context.Context) (shared.ID, error) { return shared.ID(u), nil }

func handlerFor(s *store, user shared.ID) http.Handler {
	return httpserver.NewHandler(nil, treeshttp.NewHandler(trees.NewService(s, s, s), signedIn(user)), nil, nil, nil)
}

func ask(handler http.Handler, method, target, body string) (int, string) {
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, httptest.NewRequest(method, target, strings.NewReader(body)))
	return answer.Code, answer.Body.String()
}

// create makes a tree and returns its ID.
func create(t *testing.T, handler http.Handler, body string) string {
	t.Helper()
	status, answer := ask(handler, http.MethodPost, "/api/trees", body)
	var tree struct{ ID string }
	if err := json.Unmarshal([]byte(answer), &tree); err != nil || status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	return tree.ID
}

func TestTRE009CreatedTreeIsGivenAndListed(t *testing.T) {
	for _, languages := range []string{`"mainLanguage":"uk"`, `"mainLanguage":"uk","secondLanguage":"en"`} {
		handler := handlerFor(&store{}, shared.NewID())
		if status, body := ask(handler, http.MethodGet, "/api/trees", ""); status != http.StatusOK || body != `{"trees":[]}` {
			t.Errorf("empty list = %d %s", status, body)
		}
		id := create(t, handler, `{"name":"Koval",`+languages+`}`)
		want := `{"id":"` + id + `","mainLanguage":"uk","name":"Koval","version":1}`
		if strings.Contains(languages, "second") {
			want = `{"id":"` + id + `","mainLanguage":"uk","name":"Koval","secondLanguage":"en","version":1}`
		}
		if status, body := ask(handler, http.MethodGet, "/api/trees/"+id, ""); status != http.StatusOK || body != want {
			t.Errorf("tree = %d %s, want %s", status, body, want)
		}
		if status, body := ask(handler, http.MethodGet, "/api/trees", ""); status != http.StatusOK || body != `{"trees":[`+want+`]}` {
			t.Errorf("list = %d %s, want %s", status, body, want)
		}
	}
}

func TestMAP011RefusedTreeHasACode(t *testing.T) {
	tests := []struct {
		body   string
		status int
		code   string
	}{
		{`{"name":"","mainLanguage":"uk"}`, http.StatusUnprocessableEntity, "tree_name_empty"},
		{`{"mainLanguage":"uk"}`, http.StatusUnprocessableEntity, "tree_name_empty"},
		{`{"name":"Koval","mainLanguage":"u"}`, http.StatusUnprocessableEntity, "language_malformed"},
		{`{"name":"Koval"}`, http.StatusUnprocessableEntity, "language_malformed"},
		{`{"name":"Koval","mainLanguage":"uk","secondLanguage":"uk"}`, http.StatusUnprocessableEntity, "languages_equal"},
		{`{"name":`, http.StatusBadRequest, "bad_request"},
		{``, http.StatusBadRequest, "bad_request"},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			s := &store{}
			status, body := ask(handlerFor(s, shared.NewID()), http.MethodPost, "/api/trees", tt.body)
			if want := `{"code":"` + tt.code + `"}`; status != tt.status || body != want {
				t.Errorf("answer = %d %s, want %d %s", status, body, tt.status, want)
			}
			if len(s.trees) != 0 {
				t.Error("a refused tree was saved")
			}
		})
	}
}

func TestMAP011MalformedIDHasACode(t *testing.T) {
	status, body := ask(handlerFor(&store{}, shared.NewID()), http.MethodGet, "/api/trees/koval", "")
	if status != http.StatusBadRequest || body != `{"code":"bad_request"}` {
		t.Errorf("answer = %d %s", status, body)
	}
}

func TestMAP003StrangerCanNotLearnThatATreeExists(t *testing.T) {
	s := &store{}
	id := create(t, handlerFor(s, shared.NewID()), `{"name":"Koval","mainLanguage":"uk"}`)

	stranger := handlerFor(s, shared.NewID())
	status, body := ask(stranger, http.MethodGet, "/api/trees/"+id, "")
	missingStatus, missingBody := ask(stranger, http.MethodGet, "/api/trees/"+shared.NewID().String(), "")
	if status != http.StatusNotFound || body != `{"code":"not_found"}` {
		t.Errorf("answer = %d %s", status, body)
	}
	if status != missingStatus || body != missingBody {
		t.Errorf("a tree of another user gives %d %s, and a missing one gives %d %s", status, body, missingStatus, missingBody)
	}
	if status, body := ask(stranger, http.MethodGet, "/api/trees", ""); status != http.StatusOK || body != `{"trees":[]}` {
		t.Errorf("list = %d %s", status, body)
	}
}

func TestTRE009LanguagesAreChangedAndTheSecondIsRemoved(t *testing.T) {
	handler := handlerFor(&store{}, shared.NewID())
	id := create(t, handler, `{"name":"Koval","mainLanguage":"uk","secondLanguage":"en"}`)
	status, body := ask(handler, http.MethodPut, "/api/trees/"+id, `{"version":1,"name":"Melnyk","mainLanguage":"he"}`)
	want := `{"id":"` + id + `","mainLanguage":"he","name":"Melnyk","version":2}`
	if status != http.StatusOK || body != want {
		t.Errorf("answer = %d %s, want %s", status, body, want)
	}
	if status, body := ask(handler, http.MethodGet, "/api/trees/"+id, ""); status != http.StatusOK || body != want {
		t.Errorf("tree = %d %s, want %s", status, body, want)
	}
}

func TestMAP009OldVersionIsRefusedWithTheNewerValue(t *testing.T) {
	handler := handlerFor(&store{}, shared.NewID())
	id := create(t, handler, `{"name":"Koval","mainLanguage":"uk"}`)
	_, newer := ask(handler, http.MethodPut, "/api/trees/"+id, `{"version":1,"name":"Melnyk","mainLanguage":"uk"}`)
	for _, version := range []string{`"version":1,`, `"version":3,`, ``} {
		status, body := ask(handler, http.MethodPut, "/api/trees/"+id, `{`+version+`"name":"Lysenko","mainLanguage":"uk"}`)
		if want := `{"code":"tree_changed","tree":` + newer + `}`; status != http.StatusConflict || body != want {
			t.Errorf("%s answer = %d %s, want %s", version, status, body, want)
		}
	}
	if _, body := ask(handler, http.MethodGet, "/api/trees/"+id, ""); body != newer {
		t.Errorf("tree = %s, want %s", body, newer)
	}
}

func TestMAP011RefusedChangeHasACode(t *testing.T) {
	handler := handlerFor(&store{}, shared.NewID())
	id := create(t, handler, `{"name":"Koval","mainLanguage":"uk"}`)
	for values, code := range map[string]string{
		`"name":" ","mainLanguage":"uk"`:                           "tree_name_empty",
		`"name":"Koval","mainLanguage":"u"`:                        "language_malformed",
		`"name":"Koval","mainLanguage":"uk","secondLanguage":"uk"`: "languages_equal",
	} {
		status, body := ask(handler, http.MethodPut, "/api/trees/"+id, `{"version":1,`+values+`}`)
		if want := `{"code":"` + code + `"}`; status != http.StatusUnprocessableEntity || body != want {
			t.Errorf("answer = %d %s, want %s", status, body, want)
		}
	}
}

func TestMAP003StrangerCanNotChangeATree(t *testing.T) {
	s := &store{}
	id := create(t, handlerFor(s, shared.NewID()), `{"name":"Koval","mainLanguage":"uk"}`)
	for _, target := range []string{id, shared.NewID().String()} {
		status, body := ask(handlerFor(s, shared.NewID()), http.MethodPut, "/api/trees/"+target, `{"version":7,"name":"Melnyk","mainLanguage":"uk"}`)
		if status != http.StatusNotFound || body != `{"code":"not_found"}` {
			t.Errorf("answer = %d %s", status, body)
		}
	}
}
