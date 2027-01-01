package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	genealogyhttp "github.com/olehmushka/nothlir/server/internal/genealogy/http"
	"github.com/olehmushka/nothlir/server/internal/platform/httpserver"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// store keeps people in memory. Only the owner may see its one tree.
type store struct {
	owner, tree shared.ID
	people      []genealogy.Person
	parentages  []genealogy.Parentage
	unions      []genealogy.Union
	first       *genealogy.FirstPerson
	deleted     deletedRows
}

// deletedRows are what a deletion hides. The oldest deletion is the first one.
type deletedRows struct {
	people     []genealogy.Person
	times      []time.Time
	parentages []genealogy.Parentage
	unions     []genealogy.Union
}

func newStore() *store { return &store{owner: shared.NewID(), tree: shared.NewID()} }

func (s *store) Add(_ context.Context, person genealogy.Person) error {
	s.people = append(s.people, person)
	return nil
}

func (s *store) Person(_ context.Context, tree, id shared.ID) (genealogy.Person, error) {
	for _, person := range s.people {
		if person.Tree == tree && person.ID == id {
			return person, nil
		}
	}
	return genealogy.Person{}, genealogy.ErrNotFound
}

func (s *store) People(_ context.Context, _ shared.ID, ids []shared.ID) ([]genealogy.Person, error) {
	return slices.DeleteFunc(slices.Clone(s.people), func(person genealogy.Person) bool { return !slices.Contains(ids, person.ID) }), nil
}

func (s *store) LinksOf(_ context.Context, _ shared.ID, people []shared.ID) ([]genealogy.Parentage, []genealogy.Union, error) {
	hasNone := func(one, other shared.ID) bool {
		return !slices.Contains(people, one) && !slices.Contains(people, other)
	}
	parentages := slices.DeleteFunc(slices.Clone(s.parentages), func(link genealogy.Parentage) bool { return hasNone(link.Child, link.Parent) })
	unions := slices.DeleteFunc(slices.Clone(s.unions), func(union genealogy.Union) bool { return hasNone(union.Partners[0], union.Partners[1]) })
	return parentages, unions, nil
}

func (s *store) PersonForDeletion(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	return s.Person(ctx, tree, id)
}

// move takes the rows that match out of one list, and returns both lists.
func move[T any](from, to []T, matches func(T) bool) (left, moved []T) {
	for _, row := range from {
		if matches(row) {
			to = append(to, row)
		} else {
			left = append(left, row)
		}
	}
	return left, to
}

// DeletePerson gives each deletion a time of its own, one microsecond after the one before.
func (s *store) DeletePerson(_ context.Context, _, id shared.ID) error {
	s.people, s.deleted.people = move(s.people, s.deleted.people, func(person genealogy.Person) bool { return person.ID == id })
	s.parentages, s.deleted.parentages = move(s.parentages, s.deleted.parentages,
		func(link genealogy.Parentage) bool { return link.Child == id || link.Parent == id })
	s.unions, s.deleted.unions = move(s.unions, s.deleted.unions,
		func(union genealogy.Union) bool { return slices.Contains(union.Partners[:], id) })
	last := time.Date(2027, 1, 1, 10, 0, 0, 0, time.UTC)
	if count := len(s.deleted.times); count > 0 {
		last = s.deleted.times[count-1]
	}
	s.deleted.times = append(s.deleted.times, last.Add(time.Microsecond))
	return nil
}

func (s *store) RestorePerson(_ context.Context, tree, id shared.ID) (time.Time, error) {
	index := slices.IndexFunc(s.deleted.people, func(person genealogy.Person) bool { return person.ID == id && person.Tree == tree })
	if index < 0 {
		return time.Time{}, genealogy.ErrNotFound
	}
	deletedAt := s.deleted.times[index]
	s.people = append(s.people, s.deleted.people[index])
	s.deleted.people = slices.Delete(s.deleted.people, index, index+1)
	s.deleted.times = slices.Delete(s.deleted.times, index, index+1)
	isBack := func(id shared.ID) bool {
		return slices.ContainsFunc(s.people, func(person genealogy.Person) bool { return person.ID == id })
	}
	s.deleted.parentages, s.parentages = move(s.deleted.parentages, s.parentages,
		func(link genealogy.Parentage) bool { return isBack(link.Child) && isBack(link.Parent) })
	s.deleted.unions, s.unions = move(s.deleted.unions, s.unions,
		func(union genealogy.Union) bool { return isBack(union.Partners[0]) && isBack(union.Partners[1]) })
	return deletedAt, nil
}

func (s *store) DeletedPart(_ context.Context, _ shared.ID, after *genealogy.DeletedPlace, count int) ([]genealogy.DeletedEntry, error) {
	var entries []genealogy.DeletedEntry
	for i, person := range slices.Backward(s.deleted.people) {
		if after != nil && !s.deleted.times[i].Before(after.DeletedAt) || len(entries) == count {
			continue
		}
		entry := genealogy.DeletedEntry{Place: genealogy.DeletedPlace{DeletedAt: s.deleted.times[i], Person: person.ID}}
		if name, ok := person.MainName(); ok {
			entry.MainName = &name
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (s *store) AddedFirst(context.Context, shared.ID) (shared.ID, error) {
	if len(s.people) == 0 {
		return shared.ID{}, genealogy.ErrNotFound
	}
	return s.people[0].ID, nil
}

func (s *store) ForgetFirstPerson(context.Context, shared.ID) error {
	s.first = nil
	return nil
}

// PersonForChange copies the names, so that a refused command can't change them here.
func (s *store) PersonForChange(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	person, err := s.Person(ctx, tree, id)
	person.Names = slices.Clone(person.Names)
	return person, err
}

func (s *store) StartWith(_ context.Context, _, person shared.ID) error {
	if s.first == nil {
		s.first = &genealogy.FirstPerson{Person: person, Version: 1}
	}
	return nil
}

func (s *store) FirstPerson(context.Context, shared.ID) (*genealogy.FirstPerson, error) {
	return s.first, nil
}

func (s *store) FirstPersonForChange(context.Context, shared.ID) (*genealogy.FirstPerson, error) {
	return s.first, nil
}

func (s *store) SaveFirstPerson(_ context.Context, _ shared.ID, first genealogy.FirstPerson) error {
	s.first = &first
	return nil
}

func (s *store) AddName(_ context.Context, _, id shared.ID, name genealogy.Name) error {
	for i := range s.people {
		if s.people[i].ID == id {
			s.people[i].Names = append(s.people[i].Names, name)
		}
	}
	return nil
}

func (s *store) SaveName(_ context.Context, _ shared.ID, changed genealogy.Name) error {
	for _, person := range s.people {
		for i, name := range person.Names {
			if name.ID == changed.ID {
				person.Names[i] = changed
			}
		}
	}
	return nil
}

// DeleteName makes a new list, because a person that was read before must not change.
func (s *store) DeleteName(_ context.Context, _, id shared.ID) error {
	for i := range s.people {
		s.people[i].Names = slices.DeleteFunc(slices.Clone(s.people[i].Names), func(name genealogy.Name) bool { return name.ID == id })
	}
	return nil
}

func (s *store) SaveMainName(_ context.Context, changed genealogy.Person) error {
	for i := range s.people {
		if s.people[i].ID == changed.ID {
			s.people[i].Version, s.people[i].ChosenName = changed.Version, changed.ChosenName
		}
	}
	return nil
}

func (s *store) SaveSex(_ context.Context, changed genealogy.Person) error {
	for i := range s.people {
		if s.people[i].ID == changed.ID {
			s.people[i].Sex = changed.Sex
		}
	}
	return nil
}

func (s *store) LockLinks(context.Context, shared.ID) error { return nil }

func (s *store) Parents(ctx context.Context, tree, child shared.ID) ([]genealogy.Parent, error) {
	var parents []genealogy.Parent
	for _, parentage := range s.parentages {
		if parentage.Child == child {
			person, err := s.Person(ctx, tree, parentage.Parent)
			if err != nil {
				return nil, err
			}
			parents = append(parents, genealogy.Parent{Parentage: parentage, Sex: person.Sex})
		}
	}
	return parents, nil
}

func (s *store) IsAncestor(ctx context.Context, tree, ancestor, person shared.ID, ignored []shared.ID) (bool, error) {
	for _, parentage := range s.parentages {
		if parentage.Child != person || !slices.Contains(genealogy.AncestorKinds, parentage.Kind) || slices.Contains(ignored, parentage.ID) {
			continue
		}
		if parentage.Parent == ancestor {
			return true, nil
		}
		if found, _ := s.IsAncestor(ctx, tree, ancestor, parentage.Parent, ignored); found {
			return true, nil
		}
	}
	return false, nil
}

func (s *store) AddParentage(_ context.Context, _ shared.ID, parentage genealogy.Parentage) error {
	s.parentages = append(s.parentages, parentage)
	return nil
}

func (s *store) OtherBirthParents(ctx context.Context, tree, parent shared.ID) ([]genealogy.Parent, error) {
	var others []genealogy.Parent
	for _, own := range s.parentages {
		if own.Parent != parent || own.Kind != genealogy.BirthParent {
			continue
		}
		parents, err := s.Parents(ctx, tree, own.Child)
		if err != nil {
			return nil, err
		}
		for _, other := range parents {
			if other.Parent != parent && other.Kind == genealogy.BirthParent {
				others = append(others, other)
			}
		}
	}
	return others, nil
}

func (s *store) SaveParentage(_ context.Context, _ shared.ID, changed genealogy.Parentage) error {
	for i := range s.parentages {
		if s.parentages[i].ID == changed.ID {
			s.parentages[i] = changed
		}
	}
	return nil
}

func (s *store) DeleteParentage(_ context.Context, _, id shared.ID) error {
	s.parentages = slices.DeleteFunc(s.parentages, func(parentage genealogy.Parentage) bool { return parentage.ID == id })
	return nil
}

func (s *store) Union(_ context.Context, tree, id shared.ID) (genealogy.Union, error) {
	return s.unionThat(tree, func(union genealogy.Union) bool { return union.ID == id })
}

func (s *store) UnionOf(_ context.Context, tree shared.ID, partners genealogy.Partners) (genealogy.Union, error) {
	return s.unionThat(tree, func(union genealogy.Union) bool { return union.Partners == partners })
}

func (s *store) unionThat(tree shared.ID, matches func(genealogy.Union) bool) (genealogy.Union, error) {
	index := slices.IndexFunc(s.unions, matches)
	if tree != s.tree || index < 0 {
		return genealogy.Union{}, genealogy.ErrNotFound
	}
	return s.unions[index], nil
}

func (s *store) AddUnion(_ context.Context, _ shared.ID, union genealogy.Union) error {
	s.unions = append(s.unions, union)
	return nil
}

func (s *store) SaveUnionKind(_ context.Context, _ shared.ID, changed genealogy.Union) error {
	for i := range s.unions {
		if s.unions[i].ID == changed.ID {
			s.unions[i] = changed
		}
	}
	return nil
}

func (s *store) DeleteUnion(_ context.Context, _ shared.ID, deleted genealogy.Union) error {
	s.unions = slices.DeleteFunc(s.unions, func(union genealogy.Union) bool { return union.ID == deleted.ID })
	return nil
}

// IsUnionDeleted remembers nothing, because the database has its own tests for this.
func (s *store) IsUnionDeleted(context.Context, shared.ID, genealogy.Partners) (bool, error) {
	return false, nil
}

func (s *store) PrepareList(context.Context, shared.ID, genealogy.Language) error { return nil }

func (s *store) SaveInList(context.Context, genealogy.Person) error { return nil }

// ListPart sorts by the surname only, because the database has its own tests for the order.
func (s *store) ListPart(_ context.Context, _ shared.ID, start string, after *genealogy.Place, count int) ([]genealogy.ListEntry, error) {
	var entries []genealogy.ListEntry
	for _, person := range s.people {
		matches := func(name string) bool { return strings.HasPrefix(name, start) }
		if start != "" && !slices.ContainsFunc(person.FilteredNames(), matches) {
			continue
		}
		entry := genealogy.ListEntry{Place: person.PlaceIn("uk")}
		if name, ok := person.MainName(); ok {
			entry.MainName = &name
		}
		entries = append(entries, entry)
	}
	slices.SortStableFunc(entries, func(a, b genealogy.ListEntry) int {
		if (a.Place.Surname == "") != (b.Place.Surname == "") {
			return strings.Compare(b.Place.Surname, a.Place.Surname)
		}
		return strings.Compare(a.Place.Surname, b.Place.Surname)
	})
	if after != nil {
		last := slices.IndexFunc(entries, func(entry genealogy.ListEntry) bool { return entry.Place == *after })
		entries = entries[last+1:]
	}
	return entries[:min(count, len(entries))], nil
}

func (s *store) Record(context.Context, genealogy.Change) error { return nil }

func (s *store) InTransaction(ctx context.Context, work func(context.Context) error) error {
	return work(ctx)
}

func (s *store) MayRead(_ context.Context, user, tree shared.ID) (bool, error) {
	return user == s.owner && tree == s.tree, nil
}

func (s *store) MayChange(ctx context.Context, user, tree shared.ID) (bool, error) {
	return s.MayRead(ctx, user, tree)
}

func (s *store) Languages(ctx context.Context, user, tree shared.ID) (genealogy.Languages, error) {
	if ok, _ := s.MayRead(ctx, user, tree); !ok {
		return genealogy.Languages{}, genealogy.ErrNotFound
	}
	second := genealogy.Language("en")
	return genealogy.Languages{Main: "uk", Second: &second}, nil
}

type signedIn shared.ID

func (u signedIn) CurrentUser(context.Context) (shared.ID, error) { return shared.ID(u), nil }

func handlerFor(s *store, user shared.ID) http.Handler {
	return httpserver.NewHandler(nil, nil, genealogyhttp.NewHandler(genealogy.NewService(s, s, s, s), signedIn(user)), nil, nil)
}

func ask(handler http.Handler, method, target, body string) (int, string) {
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, httptest.NewRequest(method, target, strings.NewReader(body)))
	return answer.Code, answer.Body.String()
}

func (s *store) address() string { return "/api/trees/" + s.tree.String() + "/people" }

func TestAddedPersonIsGiven(t *testing.T) {
	tests := []struct {
		name, body string
		// want has the signs PERSON, NAME0, NAME1 and SEX in place of the IDs.
		want string
	}{
		{"GEN-040: without anything", `{}`, `{"id":"PERSON","version":1,"names":[]}`},
		{"GEN-019: only the sex", `{"names":[],"sex":"other"}`,
			`{"id":"PERSON","version":1,"names":[],"sex":{"id":"SEX","status":"open","value":"other","version":1}}`},
		{"GEN-015: the birth name is the main one",
			`{"names":[
				{"type":"married","forms":[{"language":"en","original":true,"surname":" Bondar "}]},
				{"type":"birth","forms":[
					{"language":"uk","original":true,"givenName":"Олена","patronymic":"Іванівна","surname":"Коваль","prefix":"пані","suffix":"молодша"},
					{"language":"en","original":false,"givenName":"Olena","surname":"Koval","fullName":"Koval Olena"}]}]}`,
			`{"id":"PERSON","version":1,"mainNameId":"NAME1","names":[` +
				`{"forms":[{"fullName":"Bondar","language":"en","original":true,"script":"Latn","surname":"Bondar"}],` +
				`"id":"NAME0","status":"open","type":"married","version":1},` +
				`{"forms":[{"fullName":"пані Олена Іванівна Коваль молодша","givenName":"Олена","language":"uk","original":true,` +
				`"patronymic":"Іванівна","prefix":"пані","script":"Cyrl","suffix":"молодша","surname":"Коваль"},` +
				`{"fullName":"Koval Olena","givenName":"Olena","language":"en","original":false,"script":"Latn","surname":"Koval"}],` +
				`"id":"NAME1","status":"open","type":"birth","version":1}]}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newStore()
			handler := handlerFor(s, s.owner)
			status, created := ask(handler, http.MethodPost, s.address(), tt.body)
			if status != http.StatusCreated || len(s.people) != 1 {
				t.Fatalf("answer = %d %s", status, created)
			}
			person := s.people[0]
			ids := []string{"PERSON", person.ID.String()}
			for i, name := range person.Names {
				ids = append(ids, "NAME"+string(rune('0'+i)), name.ID.String())
			}
			if person.Sex != nil {
				ids = append(ids, "SEX", person.Sex.ID.String())
			}
			want := strings.NewReplacer(ids...).Replace(tt.want)
			if !sameJSON(t, created, want) {
				t.Errorf("created = %s, want %s", created, want)
			}
			if status, got := ask(handler, http.MethodGet, s.address()+"/"+person.ID.String(), ""); status != http.StatusOK || got != created {
				t.Errorf("person = %d %s, want %s", status, got, created)
			}
		})
	}
}

// sameJSON compares without the order of the fields.
func sameJSON(t *testing.T, a, b string) bool {
	t.Helper()
	var texts [2]string
	for i, text := range []string{a, b} {
		var value any
		if err := json.Unmarshal([]byte(text), &value); err != nil {
			t.Fatalf("%s: %v", text, err)
		}
		sorted, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		texts[i] = string(sorted)
	}
	return texts[0] == texts[1]
}

// MAP-011
func TestMAP011RefusedPersonHasACode(t *testing.T) {
	const form = `{"language":"en","original":true,"fullName":"Olena"}`
	tests := []struct {
		body   string
		status int
		code   string
	}{
		{`{"sex":"unknown"}`, http.StatusUnprocessableEntity, "sex_malformed"},
		{`{"names":[{"type":"wrong","forms":[` + form + `]}]}`, http.StatusUnprocessableEntity, "name_type_unknown"},
		{`{"names":[{"type":"birth","forms":[]}]}`, http.StatusUnprocessableEntity, "name_without_form"},
		{`{"names":[{"type":"birth"}]}`, http.StatusUnprocessableEntity, "name_without_form"},
		{`{"names":[{"type":"birth","forms":[` + form + `,` + form + `]}]}`, http.StatusUnprocessableEntity, "name_not_one_original"},
		{`{"names":[{"type":"birth","forms":[{"language":"en","original":true,"surname":" "}]}]}`, http.StatusUnprocessableEntity, "name_form_empty"},
		{`{"names":[{"type":"birth","forms":[{"language":"e","original":true,"surname":"Koval"}]}]}`, http.StatusUnprocessableEntity, "language_malformed"},
		{`{"names":`, http.StatusBadRequest, "bad_request"},
		{``, http.StatusBadRequest, "bad_request"},
	}
	for _, tt := range tests {
		t.Run(tt.body, func(t *testing.T) {
			s := newStore()
			status, body := ask(handlerFor(s, s.owner), http.MethodPost, s.address(), tt.body)
			if want := `{"code":"` + tt.code + `"}`; status != tt.status || body != want {
				t.Errorf("answer = %d %s, want %d %s", status, body, tt.status, want)
			}
			if len(s.people) != 0 {
				t.Error("a refused person was saved")
			}
		})
	}
}

// MAP-003
func TestMAP003HiddenAndMissingPeopleGiveTheSameAnswer(t *testing.T) {
	s := newStore()
	owner, stranger := handlerFor(s, s.owner), handlerFor(s, shared.NewID())
	if status, body := ask(owner, http.MethodPost, s.address(), `{}`); status != http.StatusCreated {
		t.Fatalf("answer = %d %s", status, body)
	}
	person := "/" + s.people[0].ID.String()
	for _, tt := range []struct {
		name           string
		handler        http.Handler
		method, target string
	}{
		{"missing person", owner, http.MethodGet, s.address() + "/" + shared.NewID().String()},
		{"missing tree", owner, http.MethodGet, "/api/trees/" + shared.NewID().String() + "/people" + person},
		{"tree of another user", stranger, http.MethodGet, s.address() + person},
		{"list of a missing tree", owner, http.MethodGet, "/api/trees/" + shared.NewID().String() + "/people"},
		{"list of a tree of another user", stranger, http.MethodGet, s.address()},
		{"adding to a missing tree", owner, http.MethodPost, "/api/trees/" + shared.NewID().String() + "/people"},
		{"adding to a tree of another user", stranger, http.MethodPost, s.address()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The sex is wrong, but a stranger must not get a code that only members get.
			if status, body := ask(tt.handler, tt.method, tt.target, `{"sex":"wrong"}`); status != http.StatusNotFound || body != `{"code":"not_found"}` {
				t.Errorf("answer = %d %s", status, body)
			}
		})
	}
	if len(s.people) != 1 {
		t.Errorf("%d people, want 1", len(s.people))
	}
}
