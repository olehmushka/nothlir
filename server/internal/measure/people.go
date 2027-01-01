package measure

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"iter"
	mathrand "math/rand/v2"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	genealogypostgres "github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	genealogytrees "github.com/olehmushka/nothlir/server/internal/genealogy/trees"
	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/kinship"
	kinshipgenealogy "github.com/olehmushka/nothlir/server/internal/kinship/genealogy"
	"github.com/olehmushka/nothlir/server/internal/platform/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
	treespostgres "github.com/olehmushka/nothlir/server/internal/trees/postgres"
)

// InDatabase makes a new database on the same server, and calls work with its address. The real tables are always in the
// schema nothlir, so a schema of its own would not be enough. It always deletes the database at the end, also when work
// fails or the context is cancelled.
func InDatabase(ctx context.Context, databaseURL string, work func(ctx context.Context, address string) error) (err error) {
	config, err := pgx.ParseConfig(databaseURL)
	if err != nil {
		// The cause can repeat a part of the address, and so a part of the password.
		return ErrAddress
	}
	// The name is new each time, so the command never deletes something that it did not make.
	name := "measure_" + strings.ToLower(rand.Text())
	address, err := withDatabase(databaseURL, name)
	if err != nil {
		return err
	}
	defer func() {
		// The user may have stopped the command, and the database must still be deleted.
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), dropTimeout)
		defer cancel()
		err = errors.Join(err, execute(ctx, config, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"))
	}()
	if err := execute(ctx, config, "CREATE DATABASE "+name); err != nil {
		return err
	}
	return work(ctx, address)
}

// withDatabase returns the address with another database in it.
func withDatabase(databaseURL, name string) (string, error) {
	// An address can also be words, such as "host=localhost dbname=nothlir". The last word wins.
	address := databaseURL + " dbname=" + name
	if strings.HasPrefix(databaseURL, "postgres://") || strings.HasPrefix(databaseURL, "postgresql://") {
		parsed, err := url.Parse(databaseURL)
		if err != nil {
			return "", ErrAddress
		}
		query := parsed.Query()
		query.Del("dbname")
		query.Del("database")
		parsed.Path, parsed.RawQuery = "/"+name, query.Encode()
		address = parsed.String()
	}
	// With a wrong address, the work would change the data of the user.
	if config, err := pgx.ParseConfig(address); err != nil || config.Database != name {
		return "", ErrAddress
	}
	return address, nil
}

func execute(ctx context.Context, config *pgx.ConnConfig, sql string) error {
	connection, err := pgx.ConnectConfig(ctx, config)
	if err != nil {
		return fmt.Errorf("cannot connect to the database: %w", err)
	}
	defer connection.Close(ctx)
	if _, err := connection.Exec(ctx, sql); err != nil {
		return fmt.Errorf("%s: %w", sql, err)
	}
	return nil
}

// The invented people have names in these two languages.
const mainLanguage, secondLanguage = "uk", "en"

// People is a tree of invented people in the real tables, with the real services of Genealogy and Kinship.
type People struct {
	Service    *genealogy.Service
	Kinship    *kinship.Service
	User, Tree shared.ID
	// Count is how many people are in the tree. They have the numbers from 1 to Count.
	Count int

	// families is what Kinship asks. It also answers with more links than a tree view has.
	families kinship.Genealogy
	database *postgres.Database
	store    *genealogypostgres.Store
}

// LoadPeople applies the migrations to an empty database, and fills a new tree with the objects. The caller must
// close the people.
func LoadPeople(ctx context.Context, address string, objects iter.Seq[invent.Object]) (_ *People, err error) {
	database, err := postgres.New(address)
	if err != nil {
		return nil, err
	}
	defer func() {
		if err != nil {
			database.Close()
		}
	}()
	if err := database.Start(ctx); err != nil {
		return nil, err
	}
	treeStore := treespostgres.NewStore(database)
	treeService := trees.NewService(treeStore, treeStore, database)
	store := genealogypostgres.NewStore(database)
	second := secondLanguage
	user := shared.NewID()
	tree, err := treeService.Create(ctx, user, "Invented", mainLanguage, &second)
	if err != nil {
		return nil, fmt.Errorf("cannot create the tree: %w", err)
	}
	count, err := copyTree(ctx, address, tree.ID, objects)
	if err != nil {
		return nil, err
	}
	service := genealogy.NewService(store, store, database, genealogytrees.NewAccess(treeService))
	families := kinshipgenealogy.NewFamilies(service)
	return &People{
		Service:  service,
		Kinship:  kinship.NewService(families, treeService),
		User:     user,
		Tree:     tree.ID,
		Count:    count,
		families: families,
		database: database,
		store:    store,
	}, nil
}

// Close closes the connections to the database.
func (p *People) Close() {
	p.database.Close()
}

// copyTree writes the same rows as the application, but with the copy command. It returns the number of people.
func copyTree(ctx context.Context, address string, tree shared.ID, objects iter.Seq[invent.Object]) (int, error) {
	connection, err := pgx.Connect(ctx, address)
	if err != nil {
		return 0, fmt.Errorf("cannot connect to the database: %w", err)
	}
	defer connection.Close(context.WithoutCancel(ctx))
	if _, err := connection.Exec(ctx, "SET search_path TO nothlir"); err != nil {
		return 0, fmt.Errorf("cannot use the schema: %w", err)
	}
	count, err := copyPeople(ctx, connection, tree, objects)
	if err != nil {
		return 0, err
	}
	if err := copyLinks(ctx, connection, tree, objects); err != nil {
		return 0, err
	}
	// PostgreSQL does this on its own, but only after some time.
	const analyze = "ANALYZE people, names, name_forms, sexes, parentages, unions, union_kinds"
	if _, err := connection.Exec(ctx, analyze); err != nil {
		return 0, fmt.Errorf("cannot collect the statistics: %w", err)
	}
	return count, nil
}

// copyPeople gives each person one name and a sex. All three have the same ID, which is allowed because they are in
// different tables.
func copyPeople(ctx context.Context, connection *pgx.Conn, tree shared.ID, objects iter.Seq[invent.Object]) (int, error) {
	count, err := copyRows(ctx, connection, "people", []string{"tree", "id", "version"}, objects,
		func(p invent.Person, yield func(...any) bool) bool { return yield(tree, UUID(p.ID), 1) })
	if err != nil {
		return 0, err
	}
	_, err = copyRows(ctx, connection, "names", []string{"tree", "id", "person", "position", "status", "version", "type"}, objects,
		func(p invent.Person, yield func(...any) bool) bool {
			return yield(tree, UUID(p.ID), UUID(p.ID), 0, string(genealogy.Open), 1, string(genealogy.Birth))
		})
	if err != nil {
		return 0, err
	}
	scripts := map[string]string{mainLanguage: "Cyrl", secondLanguage: "Latn"}
	_, err = copyRows(ctx, connection, "name_forms",
		[]string{"tree", "name", "position", "language", "script", "full_name", "given_name", "surname", "original"}, objects,
		func(p invent.Person, yield func(...any) bool) bool {
			for position, form := range p.NameForms {
				fullName := strings.TrimSpace(form.GivenName + " " + form.Surname)
				if !yield(tree, UUID(p.ID), position, form.Language, scripts[form.Language], fullName, form.GivenName, form.Surname,
					form.Language == mainLanguage) {
					return false
				}
			}
			return true
		})
	if err != nil {
		return 0, err
	}
	_, err = copyRows(ctx, connection, "sexes", []string{"tree", "id", "person", "status", "version", "value"}, objects,
		func(p invent.Person, yield func(...any) bool) bool {
			return yield(tree, UUID(p.ID), UUID(p.ID), string(genealogy.Open), 1, string(p.Sex))
		})
	if err != nil {
		return 0, err
	}
	return count, nil
}

// copyLinks numbers the links from 1 for their IDs. The unions come after the parentages, because Genealogy expects that a
// parentage and a union never have the same ID. Every union is a marriage, so that a read also has to find its kind.
func copyLinks(ctx context.Context, connection *pgx.Conn, tree shared.ID, objects iter.Seq[invent.Object]) error {
	number := 0
	parentages, err := copyRows(ctx, connection, "parentages", []string{"tree", "id", "child", "parent", "status", "version", "kind"}, objects,
		func(p invent.Parentage, yield func(...any) bool) bool {
			number++
			return yield(tree, UUID(number), UUID(p.Child), UUID(p.Parent), string(genealogy.Open), 1, p.Kind)
		})
	if err != nil {
		return err
	}
	number = parentages
	_, err = copyRows(ctx, connection, "unions", []string{"tree", "id", "first_partner", "second_partner"}, objects,
		func(u invent.Union, yield func(...any) bool) bool {
			number++
			// The smaller number has the smaller ID, and the table wants that one first.
			return yield(tree, UUID(number), UUID(min(u.Partners[0], u.Partners[1])), UUID(max(u.Partners[0], u.Partners[1])))
		})
	if err != nil {
		return err
	}
	number = parentages
	_, err = copyRows(ctx, connection, "union_kinds", []string{"tree", "id", "of_union", "status", "version", "value"}, objects,
		func(_ invent.Union, yield func(...any) bool) bool {
			number++
			return yield(tree, UUID(number), UUID(number), string(genealogy.Open), 1, string(genealogy.Marriage))
		})
	return err
}

// MakeList makes the table for the list with the code of the application.
func (p *People) MakeList(ctx context.Context) error {
	return p.database.InTransaction(ctx, func(ctx context.Context) error {
		return p.store.PrepareList(ctx, p.Tree, mainLanguage)
	})
}

// Kind is a question about the people of a tree. The application asks all of them, except FourGenerations.
type Kind string

// The kinds of reads that MAP-007 limits.
const (
	OnePerson       Kind = "one person"
	FirstPart       Kind = "first part"
	MiddlePart      Kind = "middle part"
	OneLetter       Kind = "one letter"
	Surname         Kind = "surname"
	TreeView        Kind = "tree view"
	Relatives       Kind = "relatives"
	FourGenerations Kind = "four generations"
)

// fourGenerations is how many links away someone in four generations can be. A tree view shows fewer.
const fourGenerations = 4

// Kinds are all kinds, in the order in which they are measured.
var Kinds = []Kind{OnePerson, FirstPart, MiddlePart, OneLetter, Surname, TreeView, Relatives, FourGenerations}

// IsAround says if the question is about the people around one person. The size of such an answer depends on the family.
func (k Kind) IsAround() bool {
	return k == TreeView || k == Relatives || k == FourGenerations
}

// Read asks one question, and returns the people in the answer and the time that it took. The person with the number
// decides what is asked: this person, the people around them, the part of the list that starts with them, or the start of
// their surname. The first part is the same for everybody.
func (p *People) Read(ctx context.Context, kind Kind, number int) ([]shared.ID, time.Duration, error) {
	id := shared.ID(UUID(number))
	if kind == OnePerson {
		start := time.Now()
		person, err := p.Service.Get(ctx, p.User, p.Tree, id)
		return []shared.ID{person.ID}, time.Since(start), err
	}
	if kind.IsAround() {
		return p.readAround(ctx, kind, id)
	}
	var (
		filter string
		after  *genealogy.Place
	)
	if kind != FirstPart {
		// The time of this read does not count.
		person, err := p.Service.Get(ctx, p.User, p.Tree, id)
		if err != nil {
			return nil, 0, err
		}
		place := person.PlaceIn(mainLanguage)
		switch kind {
		case MiddlePart:
			// This is just before the person. The start of each ID is different, and the rest is never zero.
			clear(place.Person[8:])
			after = &place
		case OneLetter:
			_, size := utf8.DecodeRuneInString(place.Surname)
			filter = place.Surname[:size]
		case Surname:
			filter = place.Surname
		default:
			return nil, 0, fmt.Errorf("unknown kind of read %q", kind)
		}
	}
	start := time.Now()
	part, err := p.Service.List(ctx, p.User, p.Tree, filter, after)
	took := time.Since(start)
	var found []shared.ID
	for _, person := range part.People {
		found = append(found, person.ID)
	}
	return found, took, err
}

func (p *People) readAround(ctx context.Context, kind Kind, person shared.ID) ([]shared.ID, time.Duration, error) {
	var (
		found []shared.ID
		took  time.Duration
	)
	start := time.Now()
	switch kind {
	case TreeView:
		view, err := p.Kinship.TreeView(ctx, p.User, p.Tree, person)
		took = time.Since(start)
		if err != nil {
			return nil, took, err
		}
		for _, someone := range view.People {
			found = append(found, someone.ID)
		}
	case Relatives:
		relatives, err := p.Kinship.Relatives(ctx, p.User, p.Tree, person)
		took = time.Since(start)
		if err != nil {
			return nil, took, err
		}
		found = ids(relatives.People)
	case FourGenerations:
		family, err := p.families.Around(ctx, p.User, p.Tree, person, fourGenerations)
		took = time.Since(start)
		if err != nil {
			return nil, took, err
		}
		found = ids(family.People)
	default:
		return nil, 0, fmt.Errorf("unknown kind of read %q", kind)
	}
	return found, took, nil
}

func ids(people []kinship.Person) []shared.ID {
	var found []shared.ID
	for _, person := range people {
		found = append(found, person.ID)
	}
	return found
}

// TimeReads asks the same kind of question for random people, one after another. It returns the time of each answer, and
// how many people are in the largest one. The same seed gives the same choice.
func (p *People) TimeReads(ctx context.Context, kind Kind, reads int, seed uint64) ([]time.Duration, int, error) {
	random := mathrand.New(mathrand.NewPCG(seed, 0))
	times, largest := make([]time.Duration, 0, reads), 0
	for range reads {
		number := random.IntN(p.Count) + 1
		found, took, err := p.Read(ctx, kind, number)
		if err != nil {
			return nil, 0, fmt.Errorf("cannot read %s for person %d: %w", kind, number, err)
		}
		// Finding nothing is fast, so it must not count as a good result.
		if len(found) == 0 {
			return nil, 0, fmt.Errorf("the read %s for person %d finds nobody", kind, number)
		}
		times, largest = append(times, took), max(largest, len(found))
	}
	return times, largest, nil
}
