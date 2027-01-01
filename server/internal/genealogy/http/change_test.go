package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

const koval = `{"language":"en","original":true,"fullName":"Olena Koval"}`

// personIn reads the parts of an answer that these tests need.
func personIn(t *testing.T, body string) (person struct {
	ID, MainNameID string
	Version        int64
	Names          []json.RawMessage
	Sex            json.RawMessage
}) {
	t.Helper()
	if err := json.Unmarshal([]byte(body), &person); err != nil {
		t.Fatalf("%s: %v", body, err)
	}
	return person
}

func idOf(t *testing.T, claim json.RawMessage) string {
	t.Helper()
	var value struct{ ID string }
	if err := json.Unmarshal(claim, &value); err != nil || value.ID == "" {
		t.Fatalf("%s: no ID, %v", claim, err)
	}
	return value.ID
}

// addOlena saves a person with a birth name and without a sex. It returns the address of the person and the ID of the name.
func addOlena(t *testing.T, s *store, handler http.Handler) (address, name string) {
	t.Helper()
	status, body := ask(handler, http.MethodPost, s.address(), `{"names":[{"type":"birth","forms":[`+koval+`]}]}`)
	if status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, body)
	}
	person := personIn(t, body)
	return s.address() + "/" + person.ID, idOf(t, person.Names[0])
}

// isGiven fails if the server now gives another person than the answer of the command.
func isGiven(t *testing.T, handler http.Handler, address, want string) {
	t.Helper()
	if status, got := ask(handler, http.MethodGet, address, ""); status != http.StatusOK || got != want {
		t.Errorf("person = %d %s, want %s", status, got, want)
	}
}

func TestGEN041NameIsAddedAndGiven(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, birth := addOlena(t, s, handler)
	status, body := ask(handler, http.MethodPost, address+"/names",
		`{"type":"married","forms":[{"language":"en","original":true,"givenName":"Olena","surname":"Bondar"}]}`)
	person := personIn(t, body)
	if status != http.StatusCreated || len(person.Names) != 2 || person.MainNameID != birth {
		t.Fatalf("answer = %d %s, want two names and the birth name as the main one", status, body)
	}
	want := `{"id":"` + idOf(t, person.Names[1]) + `","status":"open","version":1,"type":"married","forms":[` +
		`{"language":"en","script":"Latn","original":true,"fullName":"Olena Bondar","givenName":"Olena","surname":"Bondar"}]}`
	if !sameJSON(t, string(person.Names[1]), want) {
		t.Errorf("name = %s, want %s", person.Names[1], want)
	}
	isGiven(t, handler, address, body)
}

func TestMAP009OldVersionOfANameIsRefusedWithTheNewerName(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, name := addOlena(t, s, handler)
	status, newer := ask(handler, http.MethodPut, address+"/names/"+name, `{"version":1,"type":"birth","forms":[`+
		`{"language":"uk","original":true,"fullName":"Олена Коваль"},{"language":"en","original":false,"fullName":"Olena Koval"}]}`)
	want := `{"id":"` + name + `","status":"open","version":2,"type":"birth","forms":[` +
		`{"language":"uk","script":"Cyrl","original":true,"fullName":"Олена Коваль"},` +
		`{"language":"en","script":"Latn","original":false,"fullName":"Olena Koval"}]}`
	if status != http.StatusOK || !sameJSON(t, string(personIn(t, newer).Names[0]), want) {
		t.Fatalf("answer = %d %s, want the name %s", status, newer, want)
	}
	for _, version := range []string{`"version":1,`, `"version":3,`, ``} {
		status, body := ask(handler, http.MethodPut, address+"/names/"+name, `{`+version+`"type":"birth","forms":[`+koval+`]}`)
		if status != http.StatusConflict || !sameJSON(t, body, `{"code":"name_changed","name":`+want+`}`) {
			t.Errorf("%s answer = %d %s, want %s", version, status, body, want)
		}
	}
	isGiven(t, handler, address, newer)
}

func TestMAP009OldSexIsRefusedWithTheNewerSex(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, _ := addOlena(t, s, handler)
	change := func(body string, want int) string {
		t.Helper()
		status, answer := ask(handler, http.MethodPut, address+"/sex", body)
		if status != want {
			t.Fatalf("%s: answer = %d %s, want %d", body, status, answer, want)
		}
		return answer
	}

	set := personIn(t, change(`{"value":"male"}`, http.StatusOK)).Sex
	id := idOf(t, set)
	if want := `{"id":"` + id + `","status":"open","version":1,"value":"male"}`; !sameJSON(t, string(set), want) {
		t.Errorf("sex = %s, want %s", set, want)
	}
	// Another window saw no sex.
	if got, want := change(`{"value":"female"}`, http.StatusConflict), `{"code":"sex_changed","sex":`+string(set)+`}`; !sameJSON(t, got, want) {
		t.Errorf("answer = %s, want %s", got, want)
	}
	changed := personIn(t, change(`{"seen":{"id":"`+id+`","version":1},"value":"female"}`, http.StatusOK)).Sex
	if want := `{"id":"` + id + `","status":"open","version":2,"value":"female"}`; !sameJSON(t, string(changed), want) {
		t.Errorf("sex = %s, want %s", changed, want)
	}
	cleared := change(`{"seen":{"id":"`+id+`","version":2}}`, http.StatusOK)
	if sex := personIn(t, cleared).Sex; sex != nil {
		t.Errorf("sex = %s, want none", sex)
	}
	if got := change(`{"seen":{"id":"`+id+`","version":2},"value":"other"}`, http.StatusConflict); got != `{"code":"sex_changed"}` {
		t.Errorf("answer = %s, want no sex", got)
	}
	isGiven(t, handler, address, cleared)
}

func TestMAP011RefusedChangeOfAPersonHasACode(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	address, name := addOlena(t, s, handler)
	_, before := ask(handler, http.MethodGet, address, "")
	for _, tt := range []struct {
		method, target, body string
		status               int
		code                 string
	}{
		{http.MethodPost, "/names", `{"type":"wrong","forms":[` + koval + `]}`, http.StatusUnprocessableEntity, "name_type_unknown"},
		{http.MethodPost, "/names", ``, http.StatusBadRequest, "bad_request"},
		// ONT-040: the last form can't be removed.
		{http.MethodPut, "/names/" + name, `{"version":1,"type":"birth","forms":[]}`, http.StatusUnprocessableEntity, "name_without_form"},
		{http.MethodPut, "/names/" + name, `{"version":1,"type":"birth","forms":[` + koval + `,` + koval + `]}`, http.StatusUnprocessableEntity, "name_not_one_original"},
		{http.MethodPut, "/names/" + shared.NewID().String(), `{"version":1,"type":"birth","forms":[` + koval + `]}`, http.StatusNotFound, "not_found"},
		{http.MethodPut, "/sex", `{"value":"unknown"}`, http.StatusUnprocessableEntity, "sex_malformed"},
		{http.MethodPut, "/sex", `{"value":""}`, http.StatusUnprocessableEntity, "sex_malformed"},
	} {
		status, body := ask(handler, tt.method, address+tt.target, tt.body)
		if want := `{"code":"` + tt.code + `"}`; status != tt.status || body != want {
			t.Errorf("%s %s = %d %s, want %d %s", tt.target, tt.body, status, body, tt.status, want)
		}
	}
	isGiven(t, handler, address, before)
}

func TestMAP003StrangerCanNotChangeAPerson(t *testing.T) {
	s := newStore()
	address, name := addOlena(t, s, handlerFor(s, s.owner))
	stranger := handlerFor(s, shared.NewID())
	for _, tt := range []struct{ method, target string }{
		{http.MethodPost, "/names"}, {http.MethodPut, "/names/" + name}, {http.MethodPut, "/sex"},
	} {
		// The values are wrong, but a stranger must not get a code that only members get.
		status, body := ask(stranger, tt.method, address+tt.target, `{"type":"wrong","value":"wrong"}`)
		if status != http.StatusNotFound || body != `{"code":"not_found"}` {
			t.Errorf("%s = %d %s", tt.target, status, body)
		}
	}
}
