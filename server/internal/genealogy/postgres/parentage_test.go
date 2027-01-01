package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// someone adds a person with this sex. An empty text leaves it out.
func (f fixture) someone(t *testing.T, tree shared.ID, sex string) shared.ID {
	t.Helper()
	values := genealogy.NewPersonValues{}
	if sex != "" {
		values.Sex = &sex
	}
	return f.add(t, tree, values).ID
}

func (f fixture) link(tree, child, parent shared.ID, kind string) func(context.Context) (genealogy.Parentage, error) {
	return func(ctx context.Context) (genealogy.Parentage, error) {
		return f.people.AddParentage(ctx, f.user, tree, child, genealogy.NewParentageValues{Parent: parent, Kind: kind})
	}
}

// linked fails the test if the link is refused.
func (f fixture) linked(t *testing.T, tree, child, parent shared.ID, kind string) genealogy.Parentage {
	t.Helper()
	parentage, err := f.link(tree, child, parent, kind)(t.Context())
	if err != nil {
		t.Fatalf("%s link: %v", kind, err)
	}
	return parentage
}

// refused fails the test if the link is saved, or is refused for another reason.
func (f fixture) refused(t *testing.T, tree, child, parent shared.ID, kind string, want error) {
	t.Helper()
	before := f.count(t, "parentages")
	// The errors are compared with ==, because a wrapped one could say more (MAP-003).
	if got, err := f.link(tree, child, parent, kind)(t.Context()); err != want {
		t.Errorf("%s link = %+v, %v, want %v", kind, got, err, want)
	}
	if after := f.count(t, "parentages"); after != before {
		t.Errorf("%d links after a refused one, want %d", after, before)
	}
}

// parentsOf returns the saved links of a child without the sexes.
func (f fixture) parentsOf(t *testing.T, tree, child shared.ID) map[shared.ID]genealogy.Parentage {
	t.Helper()
	parents, err := postgres.NewStore(f.database).Parents(t.Context(), tree, child)
	if err != nil {
		t.Fatal(err)
	}
	links := map[shared.ID]genealogy.Parentage{}
	for _, parent := range parents {
		links[parent.ID] = parent.Parentage
	}
	return links
}

// ONT-020
func TestONT020ChildHasTwoBirthAndTwoAdoptiveParents(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann := f.someone(t, tree, "female")
	want := map[shared.ID]genealogy.Parentage{}
	for _, kind := range []string{"birth", "adoptive"} {
		for _, sex := range []string{"female", "male"} {
			parent := f.someone(t, tree, sex)
			got := f.linked(t, tree, ann, parent, kind)
			if got.ID == (shared.ID{}) || got.Status != genealogy.Open || got.Version != 1 ||
				got.Child != ann || got.Parent != parent || string(got.Kind) != kind {
				t.Errorf("link = %+v, want a new open %s claim", got, kind)
			}
			want[got.ID] = got
		}
	}
	if got := f.parentsOf(t, tree, ann); !reflect.DeepEqual(got, want) {
		t.Errorf("saved = %+v, want %+v", got, want)
	}
}

// ONT-020
func TestONT020OneParentHasLinksOfDifferentKinds(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	f.linked(t, tree, ann, bob, "birth")
	f.linked(t, tree, ann, bob, "genetic")
	f.refused(t, tree, ann, bob, "birth", genealogy.ErrParentageExists)
}

// ONT-021
func TestONT021TooManyParentsAreRefused(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	tests := []struct {
		name, kind string
		sexes      []string
		// The last person of the sexes is the one who gets this answer.
		want error
	}{
		{"third birth parent", "birth", []string{"female", "male", ""}, genealogy.ErrThirdBirthParent},
		{"third birth parent after unknown ones", "birth", []string{"", "other", "male"}, genealogy.ErrThirdBirthParent},
		{"third genetic parent", "genetic", []string{"female", "male", "male"}, genealogy.ErrThirdGeneticParent},
		{"second birth mother", "birth", []string{"female", "female"}, genealogy.ErrSecondBirthMother},
		{"second birth father", "birth", []string{"male", "male"}, genealogy.ErrSecondBirthFather},
		{"two birth parents of unknown sex", "birth", []string{"", ""}, nil},
		{"two birth parents of other sex", "birth", []string{"other", "other"}, nil},
		{"mother and unknown", "birth", []string{"female", ""}, nil},
		{"two genetic mothers", "genetic", []string{"female", "female"}, nil},
		{"three adoptive mothers", "adoptive", []string{"female", "female", "female"}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			child, last := f.someone(t, tree, ""), len(tt.sexes)-1
			for _, sex := range tt.sexes[:last] {
				f.linked(t, tree, child, f.someone(t, tree, sex), tt.kind)
			}
			parent := f.someone(t, tree, tt.sexes[last])
			if tt.want == nil {
				f.linked(t, tree, child, parent, tt.kind)
				return
			}
			f.refused(t, tree, child, parent, tt.kind, tt.want)
			// Another kind has no such limit, so only the kind was wrong.
			f.linked(t, tree, child, parent, "adoptive")
		})
	}
}

// ONT-022
func TestONT022NobodyIsTheirOwnAncestor(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, tt := range []struct {
		name string
		// Each kind leads from a child to the next older person. The first child is Ann, and the last parent is Bob.
		kinds []string
	}{
		{"parent", []string{"birth"}},
		{"genetic parent", []string{"genetic"}},
		{"great-grandfather", []string{"birth", "genetic", "birth"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ann := f.someone(t, tree, "female")
			bob := ann
			for _, kind := range tt.kinds {
				older := f.someone(t, tree, "male")
				f.linked(t, tree, bob, older, kind)
				bob = older
			}
			f.refused(t, tree, bob, ann, "birth", genealogy.ErrOwnAncestor)
			f.refused(t, tree, bob, ann, "genetic", genealogy.ErrOwnAncestor)
			f.linked(t, tree, bob, ann, "adoptive")
		})
	}
	t.Run("only an adoptive link leads to Bob", func(t *testing.T) {
		ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
		f.linked(t, tree, ann, bob, "adoptive")
		f.linked(t, tree, bob, ann, "birth")
	})
	t.Run("two ways to one ancestor are no circle", func(t *testing.T) {
		child, mother, father, bob := f.someone(t, tree, ""), f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "male")
		f.linked(t, tree, mother, bob, "birth")
		f.linked(t, tree, father, bob, "birth")
		f.linked(t, tree, child, mother, "birth")
		f.linked(t, tree, child, father, "birth")
		f.refused(t, tree, bob, child, "birth", genealogy.ErrOwnAncestor)
	})
}

// ONT-022: looking for a circle must not read the whole tree.
func TestONT022OnlyTheAncestorsAreRead(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	f.addMany(t, tree, 5000)
	// Each person has the next one as a parent, in groups of ten.
	f.execute(t, `INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind)
		SELECT tree, gen_random_uuid(), id, next, 'open', 1, 'birth'
		FROM (SELECT tree, id, lead(id) OVER (ORDER BY id) AS next, row_number() OVER (ORDER BY id) AS number FROM nothlir.people) AS people
		WHERE number % 10 <> 0 AND next IS NOT NULL`)
	var child shared.ID
	if err := f.database.Connection(t.Context()).QueryRow(t.Context(), "SELECT id FROM nothlir.people ORDER BY id LIMIT 1").Scan(&child); err != nil {
		t.Fatal(err)
	}
	// The plan must be good before and after PostgreSQL learns about the new rows.
	for _, prepare := range []string{"SELECT", "ANALYZE"} {
		f.execute(t, prepare)
		rows, _ := f.database.Connection(t.Context()).Query(t.Context(), "EXPLAIN (ANALYZE, COSTS OFF, TIMING OFF) "+postgres.SelectIsAncestor,
			tree, shared.NewID(), child, genealogy.AncestorKinds, nil)
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		if plan := strings.Join(lines, "\n"); strings.Contains(plan, "Seq Scan") || !strings.Contains(plan, "child = ancestors.person") {
			t.Errorf("after %s, the links are not read through the index:\n%s", prepare, plan)
		}
	}
}

// ONT-022
func TestONT022TwoLinksAtTheSameMomentMakeNoCircle(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob, chen, david := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	f.linked(t, tree, bob, chen, "birth")
	f.linked(t, tree, david, ann, "birth")
	// Ann gets the parent Bob, and Chen gets the parent David. The two changes have no person in common, so a lock of
	// people does not help.
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	second := make(chan error, 1)
	err := f.database.InTransaction(ctx, func(inside context.Context) error {
		if _, err := f.link(tree, ann, bob, "birth")(inside); err != nil {
			return err
		}
		go func() {
			_, err := f.link(tree, chen, david, "birth")(ctx)
			second <- err
		}()
		f.waitForALock(t)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := <-second; !errors.Is(err, genealogy.ErrOwnAncestor) {
		t.Errorf("second link: %v, want %v", err, genealogy.ErrOwnAncestor)
	}
	if got := f.count(t, "parentages"); got != 3 {
		t.Errorf("%d links, want 3", got)
	}
}

// Links in one tree wait for each other, also when they and a change of a name lock the same people.
func TestChangesOfLinksNeverWaitForEachOtherForever(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, ""), f.someone(t, tree, "")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	var commands []func() error
	for _, kind := range []string{"adoptive", "foster", "step", "guardian", "other"} {
		for _, pair := range [][2]shared.ID{{ann, bob}, {bob, ann}} {
			commands = append(commands, func() error {
				_, err := f.link(tree, pair[0], pair[1], kind)(ctx)
				return err
			}, func() error {
				_, err := f.people.AddName(ctx, f.user, tree, pair[0], nameValues("birth", "Olena Koval"))
				return err
			})
		}
	}
	results := make(chan error, len(commands))
	for _, command := range commands {
		go func() { results <- command() }()
	}
	for range commands {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	if got := f.count(t, "parentages"); got != 10 {
		t.Errorf("%d links, want 10", got)
	}
}

// ONT-031
func TestONT031NobodyIsTheirOwnParent(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann := f.someone(t, tree, "female")
	for _, kind := range []string{"birth", "genetic", "adoptive", "foster", "step", "guardian", "other"} {
		f.refused(t, tree, ann, ann, kind, genealogy.ErrOwnParent)
	}
}

// ONT-020
func TestONT020UnknownKindIsRefused(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, kind := range []string{"", "Birth", "godparent"} {
		f.refused(t, tree, f.someone(t, tree, ""), f.someone(t, tree, ""), kind, genealogy.ErrParentageKindUnknown)
	}
}

// ONT-030, MAP-003
func TestONT030PersonFromAnotherTreeIsLikeAMissingOne(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, bob, stranger := f.someone(t, own, "female"), f.someone(t, own, "male"), f.someone(t, another, "male")
	f.refused(t, own, ann, stranger, "birth", genealogy.ErrNotFound)
	f.refused(t, own, ann, shared.NewID(), "birth", genealogy.ErrNotFound)
	f.refused(t, own, stranger, ann, "birth", genealogy.ErrNotFound)
	f.refused(t, own, shared.NewID(), ann, "birth", genealogy.ErrNotFound)
	f.refused(t, another, ann, bob, "birth", genealogy.ErrNotFound)
	values := genealogy.NewParentageValues{Parent: bob, Kind: "birth"}
	if _, err := f.people.AddParentage(t.Context(), shared.NewID(), own, ann, values); err != genealogy.ErrNotFound {
		t.Errorf("link by a stranger: %v, want %v", err, genealogy.ErrNotFound)
	}
}

// ONT-030, ONT-031
func TestONT030DatabaseRefusesAWrongParentage(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, bob, stranger := f.someone(t, own, ""), f.someone(t, own, ""), f.someone(t, another, "")
	for _, tt := range []struct {
		name          string
		child, parent shared.ID
		code          string
	}{
		{"parent from another tree", ann, stranger, "23503"},
		{"child from another tree", stranger, ann, "23503"},
		{"own parent", ann, ann, "23514"},
		{"right link", ann, bob, ""},
		{"same link again", ann, bob, "23505"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.database.Connection(t.Context()).Exec(t.Context(),
				"INSERT INTO nothlir.parentages (tree, id, child, parent, status, version, kind) VALUES ($1, $2, $3, $4, 'open', 1, 'birth')",
				own, shared.NewID(), tt.child, tt.parent)
			var refused *pgconn.PgError
			code := ""
			if errors.As(err, &refused) {
				code = refused.Code
			}
			if code != tt.code || err != nil && code == "" {
				t.Errorf("error = %v, want the code %q", err, tt.code)
			}
		})
	}
}

// MAP-006
func TestMAP006NewLinkHasOneRecordAndARefusedOneHasNone(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	parentage := f.linked(t, tree, ann, bob, "birth")
	f.refused(t, tree, bob, ann, "birth", genealogy.ErrOwnAncestor)
	f.refused(t, tree, ann, bob, "birth", genealogy.ErrParentageExists)
	want := []record{
		{f.user, "add_person", ann, nil},
		{f.user, "add_person", bob, nil},
		{f.user, "add_parentage", parentage.ID, nil},
	}
	if got := f.recordsOf(t, tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// MAP-006
func TestMAP006NoLinkIsSavedWithoutTheRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male")
	if _, err := f.database.Connection(t.Context()).Exec(t.Context(), "ALTER TABLE nothlir.changes RENAME TO broken"); err != nil {
		t.Fatal(err)
	}
	if _, err := f.link(tree, ann, bob, "birth")(t.Context()); err == nil {
		t.Error("adding a link gave no error")
	}
	if got := f.count(t, "parentages"); got != 0 {
		t.Errorf("%d links, want 0", got)
	}
}
