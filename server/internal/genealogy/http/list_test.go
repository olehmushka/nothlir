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

// GEN-050, ONT-040
func TestGEN050ListHasTheNamesInBothLanguages(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	for _, body := range []string{
		`{}`,
		`{"names":[{"type":"birth","forms":[{"language":"en","original":true,"givenName":"Olena","surname":"Koval"},{"language":"uk","original":false,"givenName":"Олена","surname":"Коваль"}]}]}`,
		`{"names":[{"type":"birth","forms":[{"language":"he","original":true,"surname":"כהן"}]}]}`,
	} {
		if status, answer := ask(handler, http.MethodPost, s.address(), body); status != http.StatusCreated {
			t.Fatalf("answer = %d %s", status, answer)
		}
	}
	status, got := ask(handler, http.MethodGet, s.address(), "")
	want := strings.NewReplacer("NOBODY", s.people[0].ID.String(), "OLENA", s.people[1].ID.String(), "COHEN", s.people[2].ID.String()).Replace(
		`{"people":[
			{"id":"OLENA","name":{"language":"uk","script":"Cyrl","original":false,"fullName":"Олена Коваль","givenName":"Олена","surname":"Коваль"},
				"secondName":{"language":"en","script":"Latn","original":true,"fullName":"Olena Koval","givenName":"Olena","surname":"Koval"}},
			{"id":"COHEN","name":{"language":"he","script":"Hebr","original":true,"fullName":"כהן","surname":"כהן"}},
			{"id":"NOBODY"}]}`)
	if status != http.StatusOK || !sameJSON(t, got, want) {
		t.Errorf("list = %d %s, want %s", status, got, want)
	}
}

// GEN-050
func TestGEN050NextPartIsGiven(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	if status, got := ask(handler, http.MethodGet, s.address(), ""); status != http.StatusOK || got != `{"people":[]}` {
		t.Errorf("empty list = %d %s", status, got)
	}
	for range genealogy.ListPartSize + 1 {
		if status, answer := ask(handler, http.MethodPost, s.address(), `{"names":[{"type":"birth","forms":[`+koval+`]}]}`); status != http.StatusCreated {
			t.Fatalf("answer = %d %s", status, answer)
		}
	}
	type part struct {
		People []struct{ ID string }
		Next   *string
	}
	seen := map[string]bool{}
	read := func(target string, count int) part {
		t.Helper()
		status, body := ask(handler, http.MethodGet, target, "")
		var got part
		if err := json.Unmarshal([]byte(body), &got); status != http.StatusOK || err != nil || len(got.People) != count {
			t.Fatalf("part = %d %s, want %d people", status, body, count)
		}
		for _, person := range got.People {
			seen[person.ID] = true
		}
		return got
	}
	first := read(s.address(), genealogy.ListPartSize)
	if first.Next == nil {
		t.Fatal("the first part has no next one")
	}
	if last := read(s.address()+"?after="+url.QueryEscape(*first.Next), 1); last.Next != nil {
		t.Errorf("the last part has a next one: %s", *last.Next)
	}
	if len(seen) != genealogy.ListPartSize+1 {
		t.Errorf("%d different people", len(seen))
	}
}

func TestMalformedPlaceInTheListIsRefused(t *testing.T) {
	s := newStore()
	id := shared.NewID().String()
	for _, after := range []string{
		"", "%", "AAAA",
		base64.RawURLEncoding.EncodeToString([]byte(`{}`)),
		base64.RawURLEncoding.EncodeToString([]byte(`{"surname":"Koval","person":"1"}`)),
		// PostgreSQL can't read this sign.
		base64.RawURLEncoding.EncodeToString([]byte(`{"surname":"\u0000","person":"` + id + `"}`)),
		base64.RawURLEncoding.EncodeToString([]byte(`{"givenName":"\u0000","person":"` + id + `"}`)),
	} {
		status, got := ask(handlerFor(s, s.owner), http.MethodGet, s.address()+"?after="+url.QueryEscape(after), "")
		if status != http.StatusBadRequest || got != `{"code":"bad_request"}` {
			t.Errorf("%q: answer = %d %s", after, status, got)
		}
	}
}

// GEN-051
func TestGEN051ListIsFilteredByTheStartOfAName(t *testing.T) {
	s := newStore()
	handler := handlerFor(s, s.owner)
	for range genealogy.ListPartSize + 1 {
		if status, answer := ask(handler, http.MethodPost, s.address(), `{"names":[{"type":"birth","forms":[{"language":"uk","original":true,"givenName":"Олена","surname":"Коваль"}]}]}`); status != http.StatusCreated {
			t.Fatalf("answer = %d %s", status, answer)
		}
	}
	if status, answer := ask(handler, http.MethodPost, s.address(), `{}`); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, answer)
	}
	read := func(query url.Values) (people int, next string) {
		t.Helper()
		status, body := ask(handler, http.MethodGet, s.address()+"?"+query.Encode(), "")
		var got struct {
			People []struct{}
			Next   string
		}
		if err := json.Unmarshal([]byte(body), &got); status != http.StatusOK || err != nil {
			t.Fatalf("%v: answer = %d %s", query, status, body)
		}
		return len(got.People), got.Next
	}
	first, next := read(url.Values{"nameStart": {"КОВ"}})
	if first != genealogy.ListPartSize || next == "" {
		t.Fatalf("the first part has %d people and the next one %q", first, next)
	}
	if last, next := read(url.Values{"nameStart": {"ков"}, "after": {next}}); last != 1 || next != "" {
		t.Errorf("the last part has %d people and the next one %q", last, next)
	}
	if none, _ := read(url.Values{"nameStart": {"%"}}); none != 0 {
		t.Errorf("%d people have a name that starts with %%", none)
	}
}

// PostgreSQL can't read these texts.
func TestMalformedStartOfANameIsRefused(t *testing.T) {
	s := newStore()
	for _, start := range []string{"\x00", "Ко\x00", "\xff"} {
		status, got := ask(handlerFor(s, s.owner), http.MethodGet, s.address()+"?nameStart="+url.QueryEscape(start), "")
		if status != http.StatusBadRequest || got != `{"code":"bad_request"}` {
			t.Errorf("%q: answer = %d %s", start, status, got)
		}
	}
}
