package measure_test

import (
	"context"
	"errors"
	"math/rand/v2"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres/postgrestest"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func villager(id int, givenName, surname, givenNameEn, surnameEn string) invent.Person {
	return invent.Person{ID: id, Sex: invent.Female, NameForms: []invent.NameForm{
		{Language: "uk", GivenName: givenName, Surname: surname},
		{Language: "en", GivenName: givenNameEn, Surname: surnameEn},
	}}
}

// withPeople loads the objects into a new database, makes the list and calls work.
func withPeople(t *testing.T, objects []invent.Object, work func(context.Context, *measure.People)) {
	t.Helper()
	err := measure.InDatabase(t.Context(), postgrestest.Create(t), func(ctx context.Context, address string) error {
		people, err := measure.LoadPeople(ctx, address, slices.Values(objects))
		if err != nil {
			return err
		}
		defer people.Close()
		if err := people.MakeList(ctx); err != nil {
			return err
		}
		work(ctx, people)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// GEN-050, GEN-051: the reads that are measured return the right people in the right order.
func TestPeopleReadsReturnTheRightPeople(t *testing.T) {
	const (
		yana = iota + 1
		andrii
		olena
		hanna
		kyrylo
		secondOlena
		ivan
	)
	objects := []invent.Object{
		villager(yana, "Яна", "Коваль", "Yana", "Koval"), villager(andrii, "Андрій", "Коваль", "Andrii", "Koval"),
		villager(olena, "Олена", "Бондар", "Olena", "Bondar"), villager(hanna, "Ганна", "", "Hanna", ""),
		villager(kyrylo, "Кирило", "Мельник", "Kyrylo", "Melnyk"), villager(secondOlena, "Олена", "Бондар", "Olena", "Bondar"),
		villager(ivan, "Іван", "коваленко", "Ivan", "kovalenko"),
		invent.Union{Partners: [2]int{yana, ivan}},
	}
	tests := []struct {
		kind   measure.Kind
		person int
		want   []int
	}{
		{measure.OnePerson, kyrylo, []int{kyrylo}},
		{measure.FirstPart, kyrylo, []int{olena, secondOlena, ivan, andrii, yana, kyrylo, hanna}},
		{measure.MiddlePart, andrii, []int{andrii, yana, kyrylo, hanna}},
		// The two have equal names, so only the ID says who is first.
		{measure.MiddlePart, secondOlena, []int{secondOlena, ivan, andrii, yana, kyrylo, hanna}},
		{measure.MiddlePart, hanna, []int{hanna}},
		// The letter is К. Kyrylo has it in the given name.
		{measure.OneLetter, yana, []int{ivan, andrii, yana, kyrylo}},
		{measure.Surname, yana, []int{andrii, yana}},
	}
	withPeople(t, objects, func(ctx context.Context, people *measure.People) {
		if people.Count != 7 {
			t.Errorf("%d people are loaded, want 7", people.Count)
		}
		for _, tt := range tests {
			found, _, err := people.Read(ctx, tt.kind, tt.person)
			if err != nil {
				t.Errorf("%s, person %d: %v", tt.kind, tt.person, err)
			}
			var want []shared.ID
			for _, number := range tt.want {
				want = append(want, measure.UUID(number))
			}
			if !slices.Equal(found, want) {
				t.Errorf("%s, person %d: got %v, want %v", tt.kind, tt.person, found, want)
			}
		}
	})
}

// The copy command goes past the application. So this proves that it writes the same person as the application does.
func TestLoadedPersonIsLikeAnAddedOne(t *testing.T) {
	withPeople(t, []invent.Object{villager(1, "Яна", "Коваль", "Yana", "Koval")}, func(ctx context.Context, people *measure.People) {
		loaded, err := people.Service.Get(ctx, people.User, people.Tree, measure.UUID(1))
		if err != nil {
			t.Fatal(err)
		}
		female := "female"
		want, err := genealogy.NewPerson(people.Tree, genealogy.NewPersonValues{Sex: &female, Names: []genealogy.NewNameValues{
			{Type: "birth", Forms: []genealogy.NewForm{
				{Language: "uk", Original: true, Parts: genealogy.Parts{GivenName: "Яна", Surname: "Коваль"}},
				{Language: "en", Parts: genealogy.Parts{GivenName: "Yana", Surname: "Koval"}},
			}},
		}})
		if err != nil {
			t.Fatal(err)
		}
		want.ID, want.Names[0].ID, want.Sex.ID = loaded.ID, loaded.Names[0].ID, loaded.Sex.ID
		if !reflect.DeepEqual(loaded, want) {
			t.Errorf("got %+v, want %+v", loaded, want)
		}
	})
}

// This proves the same for the links.
func TestLoadedLinksAreLikeAddedOnes(t *testing.T) {
	const mother, father, loadedChild, addedChild, partner = 1, 2, 3, 4, 5
	var objects []invent.Object
	for number := mother; number <= partner; number++ {
		objects = append(objects, villager(number, "Яна", "Коваль", "Yana", "Koval"))
	}
	objects = append(objects, parentages(loadedChild, mother)...)
	objects = append(objects, invent.Union{Partners: [2]int{mother, father}})
	withPeople(t, objects, func(ctx context.Context, people *measure.People) {
		addedParentage, err := people.Service.AddParentage(ctx, people.User, people.Tree, measure.UUID(addedChild),
			genealogy.NewParentageValues{Parent: measure.UUID(mother), Kind: "birth"})
		if err != nil {
			t.Fatal(err)
		}
		marriage := "marriage"
		addedUnion, err := people.Service.AddUnion(ctx, people.User, people.Tree, measure.UUID(mother),
			genealogy.NewUnionValues{Partner: measure.UUID(partner), Kind: &marriage})
		if err != nil {
			t.Fatal(err)
		}
		around, err := people.Service.Around(ctx, people.User, people.Tree, measure.UUID(mother), 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(around.Parentages) != 2 || len(around.Unions) != 2 {
			t.Fatalf("got the parentages %+v and the unions %+v, want two of each", around.Parentages, around.Unions)
		}
		for _, link := range around.Parentages {
			want := addedParentage
			if link.ID != want.ID {
				want.ID, want.Child = link.ID, measure.UUID(loadedChild)
			}
			if link != want {
				t.Errorf("got the parentage %+v, want %+v", link, want)
			}
		}
		for _, union := range around.Unions {
			want := addedUnion
			if union.ID != want.ID && union.Kind != nil {
				kind := *want.Kind
				kind.ID = union.Kind.ID
				want = genealogy.Union{
					ID: union.ID, Partners: genealogy.Partners{measure.UUID(mother), measure.UUID(father)}, Kind: &kind,
				}
			}
			if !reflect.DeepEqual(union, want) {
				t.Errorf("got the union %+v, want %+v", union, want)
			}
		}
	})
}

func databaseExists(t *testing.T, server, name string) bool {
	t.Helper()
	connection, err := pgx.Connect(t.Context(), server)
	if err != nil {
		t.Fatal(err)
	}
	defer connection.Close(t.Context())
	var exists bool
	if err := connection.QueryRow(t.Context(), "SELECT EXISTS (SELECT FROM pg_database WHERE datname = $1)", name).Scan(&exists); err != nil {
		t.Fatal(err)
	}
	return exists
}

func TestDatabaseIsDeleted(t *testing.T) {
	failure := errors.New("a read fails")
	tests := map[string]struct {
		work func(context.Context, context.CancelFunc, *measure.People) error
		want error
	}{
		"after success": {func(context.Context, context.CancelFunc, *measure.People) error { return nil }, nil},
		// The people are not closed, so a connection is still open.
		"when a read fails": {func(context.Context, context.CancelFunc, *measure.People) error { return failure }, failure},
		"when the user stops the command": {func(ctx context.Context, cancel context.CancelFunc, people *measure.People) error {
			cancel()
			_, _, err := people.Read(ctx, measure.OnePerson, 1)
			return err
		}, context.Canceled},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := postgrestest.Create(t)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			var database string
			err := measure.InDatabase(ctx, server, func(ctx context.Context, address string) error {
				config, err := pgx.ParseConfig(address)
				if err != nil {
					return err
				}
				database = config.Database
				if !databaseExists(t, server, database) {
					t.Error("the database does not exist during the work, so this test proves nothing")
				}
				people, err := measure.LoadPeople(ctx, address, invent.Tree(100, 1))
				if err != nil {
					return err
				}
				t.Cleanup(people.Close)
				return tt.work(ctx, cancel, people)
			})
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			if databaseExists(t, server, database) {
				t.Errorf("the database %s is left", database)
			}
		})
	}
}

// The command must never write to the database of the user, in whatever form the address names it.
func TestWorkGetsAnotherDatabase(t *testing.T) {
	server := postgrestest.Create(t)
	config, err := pgx.ParseConfig(server)
	if err != nil {
		t.Fatal(err)
	}
	inQuery, err := url.Parse(server)
	if err != nil {
		t.Fatal(err)
	}
	query := inQuery.Query()
	query.Set("dbname", config.Database)
	inQuery.RawQuery = query.Encode()
	password, _ := inQuery.User.Password()
	words := "host=" + inQuery.Hostname() + " port=" + inQuery.Port() + " user=" + config.User + " password=" + password +
		" sslmode=disable dbname=" + config.Database
	for name, address := range map[string]string{"path": server, "query": inQuery.String(), "words": words} {
		t.Run(name, func(t *testing.T) {
			err := measure.InDatabase(t.Context(), address, func(ctx context.Context, address string) error {
				connection, err := pgx.Connect(ctx, address)
				if err != nil {
					return err
				}
				defer connection.Close(ctx)
				var current string
				if err := connection.QueryRow(ctx, "SELECT current_database()").Scan(&current); err != nil {
					return err
				}
				if current == config.Database || !strings.HasPrefix(current, "measure_") {
					t.Errorf("the work is in the database %s", current)
				}
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
}

func TestTimePeopleReads(t *testing.T) {
	withPeople(t, slices.Collect(invent.Tree(1000, 1)), func(ctx context.Context, people *measure.People) {
		for _, kind := range measure.Kinds {
			times, largest, err := people.TimeReads(ctx, kind, 20, 1)
			if err != nil {
				t.Errorf("%s: %v", kind, err)
			}
			if len(times) != 20 || slices.Min(times) <= 0 || slices.Max(times) > time.Minute {
				t.Errorf("%s: the times are %v", kind, times)
			}
			// The same seed asks about the same people again.
			random, want := rand.New(rand.NewPCG(1, 0)), 0
			for range 20 {
				found, _, err := people.Read(ctx, kind, random.IntN(people.Count)+1)
				if err != nil {
					t.Errorf("%s: %v", kind, err)
				}
				want = max(want, len(found))
			}
			if largest != want {
				t.Errorf("%s: the largest answer has %d people, want %d", kind, largest, want)
			}
		}
		// Finding nothing is fast, so it must be an error.
		people.Count = 1_000_000
		for _, kind := range []measure.Kind{measure.OnePerson, measure.TreeView, measure.Relatives, measure.FourGenerations} {
			if _, _, err := people.TimeReads(ctx, kind, 20, 1); err == nil {
				t.Errorf("%s: reading people who do not exist gives no error", kind)
			}
		}
	})
}
