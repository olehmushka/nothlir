package postgres_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/genealogy/postgres"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// unite adds a union with this kind. An empty text means that the kind is not known.
func (f fixture) unite(ctx context.Context, tree, one, other shared.ID, kind string) (genealogy.Union, error) {
	return f.people.AddUnion(ctx, f.user, tree, one, genealogy.NewUnionValues{Partner: other, Kind: kindOf(kind)})
}

// united fails the test if the union is refused.
func (f fixture) united(t *testing.T, tree, one, other shared.ID, kind string) genealogy.Union {
	t.Helper()
	union, err := f.unite(t.Context(), tree, one, other, kind)
	if err != nil {
		t.Fatalf("union: %v", err)
	}
	return union
}

func (f fixture) changeUnion(ctx context.Context, tree shared.ID, seen genealogy.Union, kind string) (genealogy.Union, error) {
	return f.people.ChangeUnionKind(ctx, f.user, tree, seen.ID, seenKind(seen), kindOf(kind))
}

func (f fixture) separate(ctx context.Context, tree shared.ID, seen genealogy.Union) (genealogy.Union, error) {
	return f.people.DeleteUnion(ctx, f.user, tree, seen.ID, seenKind(seen))
}

func kindOf(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func seenKind(union genealogy.Union) *genealogy.SeenUnionKind {
	if union.Kind == nil {
		return nil
	}
	return &genealogy.SeenUnionKind{ID: union.Kind.ID, Version: union.Kind.Version}
}

// hasUnions fails the test if the person has other unions than these, or has them in another order.
func (f fixture) hasUnions(t *testing.T, tree, person shared.ID, want ...genealogy.Union) {
	t.Helper()
	rows, _ := f.database.Connection(t.Context()).Query(t.Context(),
		"SELECT id FROM nothlir.unions WHERE tree = $1 AND $2 IN (first_partner, second_partner) ORDER BY position", tree, person)
	ids, err := pgx.CollectRows(rows, pgx.RowTo[shared.ID])
	if err != nil {
		t.Fatal(err)
	}
	var got []genealogy.Union
	for _, id := range ids {
		union, err := postgres.NewStore(f.database).Union(t.Context(), tree, id)
		if err != nil {
			t.Fatal(err)
		}
		got = append(got, union)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("unions = %+v, want %+v", got, want)
	}
}

// remembers fails the test if the server does not know whether the user deleted the union of these two people.
func (f fixture) remembers(t *testing.T, tree, one, other shared.ID, want bool) {
	t.Helper()
	var got bool
	if err := f.database.Connection(t.Context()).QueryRow(t.Context(), `SELECT EXISTS (SELECT FROM nothlir.deleted_unions
		WHERE tree = $1 AND first_partner = least($2::uuid, $3::uuid) AND second_partner = greatest($2::uuid, $3::uuid))`,
		tree, one, other).Scan(&got); err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("the deleted union is remembered = %v, want %v", got, want)
	}
}

// ONT-023
func TestONT023PersonHasTwoUnionsButOnlyOneWithEachPartner(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony, bob := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "male")
	first := f.united(t, tree, ann, antony, "marriage")
	second := f.united(t, tree, bob, ann, "")
	if first.ID == (shared.ID{}) || first.Kind == nil || first.Kind.ID == (shared.ID{}) || first.Kind.Status != genealogy.Open ||
		first.Kind.Version != 1 || first.Kind.Value != genealogy.Marriage {
		t.Errorf("union = %+v, want a new one with an open marriage", first)
	}
	if second.Kind != nil {
		t.Errorf("kind = %+v, want none", second.Kind)
	}
	for _, pair := range [][2]shared.ID{{ann, antony}, {antony, ann}} {
		if got, err := f.unite(t.Context(), tree, pair[0], pair[1], "living_together"); err != genealogy.ErrUnionExists || !reflect.DeepEqual(got, first) {
			t.Errorf("second union = %+v, %v, want %+v and %v", got, err, first, genealogy.ErrUnionExists)
		}
	}
	f.hasUnions(t, tree, ann, first, second)
	f.hasUnions(t, tree, antony, first)
}

// ONT-023
func TestONT023PartnersMayHaveAnySex(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	for _, sexes := range [][2]string{{"female", "female"}, {"male", "male"}, {"other", "other"}, {"", ""}, {"female", ""}, {"female", "male"}} {
		one, other := f.someone(t, tree, sexes[0]), f.someone(t, tree, sexes[1])
		f.hasUnions(t, tree, one, f.united(t, tree, one, other, "marriage"))
	}
}

// ONT-024
func TestONT024PersonWithoutANameIsAPartner(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	known, unknown := f.add(t, tree, olena()).ID, f.add(t, tree, genealogy.NewPersonValues{}).ID
	f.hasUnions(t, tree, unknown, f.united(t, tree, known, unknown, "marriage"))
}

// ONT-031, ONT-030, MAP-003
func TestONT030ONT031WrongPartnerIsRefused(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, bob, stranger := f.someone(t, own, ""), f.someone(t, own, ""), f.someone(t, another, "")
	for _, tt := range []struct {
		name            string
		user, tree      shared.ID
		person, partner shared.ID
		kind            string
		want            error
	}{
		{"own partner", f.user, own, ann, ann, "marriage", genealogy.ErrOwnPartner},
		{"wrong kind", f.user, own, ann, bob, "wrong", genealogy.ErrUnionKindMalformed},
		{"partner from another tree", f.user, own, ann, stranger, "wrong", genealogy.ErrNotFound},
		{"missing partner", f.user, own, ann, shared.NewID(), "wrong", genealogy.ErrNotFound},
		{"person from another tree", f.user, own, stranger, ann, "wrong", genealogy.ErrNotFound},
		{"missing person", f.user, own, shared.NewID(), ann, "wrong", genealogy.ErrNotFound},
		{"both from another tree", f.user, another, ann, bob, "wrong", genealogy.ErrNotFound},
		{"stranger", shared.NewID(), own, ann, bob, "wrong", genealogy.ErrNotFound},
	} {
		t.Run(tt.name, func(t *testing.T) {
			// The errors are compared with ==, because a wrapped one could say more (MAP-003).
			got, err := f.people.AddUnion(t.Context(), tt.user, tt.tree, tt.person, genealogy.NewUnionValues{Partner: tt.partner, Kind: &tt.kind})
			if err != tt.want {
				t.Errorf("union = %+v, %v, want %v", got, err, tt.want)
			}
		})
	}
	if got := f.count(t, "unions"); got != 0 {
		t.Errorf("%d unions, want 0", got)
	}
}

// ONT-023, ONT-030, ONT-031
func TestONT023DatabaseRefusesAWrongUnion(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, bob, stranger := f.someone(t, own, ""), f.someone(t, own, ""), f.someone(t, another, "")
	small, large := ann, bob
	if small.String() > large.String() {
		small, large = large, small
	}
	first, second := ann, stranger
	if first.String() > second.String() {
		first, second = second, first
	}
	for _, tt := range []struct {
		name          string
		first, second shared.ID
		code          string
	}{
		{"partner from another tree", first, second, "23503"},
		{"own partner", ann, ann, "23514"},
		{"right union", small, large, ""},
		{"same union again", small, large, "23505"},
		{"same union in the other order", large, small, "23514"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, err := f.database.Connection(t.Context()).Exec(t.Context(),
				"INSERT INTO nothlir.unions (tree, id, first_partner, second_partner) VALUES ($1, $2, $3, $4)", own, shared.NewID(), tt.first, tt.second)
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

// ONT-023: both windows saw that there is no union.
func TestONT023SameUnionFromTwoWindowsAtTheSameMomentIsRefused(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony := f.someone(t, tree, ""), f.someone(t, tree, "")
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	type result struct {
		union genealogy.Union
		err   error
	}
	var first genealogy.Union
	second := make(chan result, 1)
	err := f.database.InTransaction(ctx, func(inside context.Context) error {
		var err error
		if first, err = f.unite(inside, tree, ann, antony, "marriage"); err != nil {
			return err
		}
		go func() {
			union, err := f.unite(ctx, tree, antony, ann, "")
			second <- result{union, err}
		}()
		f.waitForALock(t)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := <-second; got.err != genealogy.ErrUnionExists || !reflect.DeepEqual(got.union, first) {
		t.Errorf("second union = %+v, %v, want %+v and %v", got.union, got.err, first, genealogy.ErrUnionExists)
	}
	f.hasUnions(t, tree, ann, first)
}

// GEN-012
func TestGEN012DeletedUnionLeavesThePeopleAndTheirChildren(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	alice, bob, ann := f.someone(t, tree, "female"), f.someone(t, tree, "male"), f.someone(t, tree, "female")
	mother, father := f.linked(t, tree, ann, alice, "birth"), f.linked(t, tree, ann, bob, "birth")
	people := []genealogy.Person{f.person(t, tree, alice), f.person(t, tree, bob), f.person(t, tree, ann)}
	// The first union came with the second birth parent. The user adds the other ones.
	union := f.unionOf(t, tree, alice, bob)
	for _, next := range []string{"marriage", "", "end"} {
		if got, err := f.separate(t.Context(), tree, union); err != nil || !reflect.DeepEqual(got, union) {
			t.Fatalf("deleted = %+v, %v, want %+v", got, err, union)
		}
		f.hasUnions(t, tree, alice)
		if _, err := f.separate(t.Context(), tree, union); err != genealogy.ErrNotFound {
			t.Errorf("deleting again: %v, want %v", err, genealogy.ErrNotFound)
		}
		if next != "end" {
			union = f.united(t, tree, alice, bob, next)
		}
	}
	f.hasLinks(t, tree, ann, mother, father)
	for _, person := range people {
		f.isSaved(t, person)
	}
}

// GEN-012
func TestGEN012DeletedUnionIsRememberedUntilTheUserAddsItAgain(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	alice, bob, olena := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	union := f.united(t, tree, alice, bob, "marriage")
	other := f.united(t, tree, alice, olena, "")
	f.remembers(t, tree, alice, bob, false)
	if _, err := f.separate(t.Context(), tree, union); err != nil {
		t.Fatal(err)
	}
	f.remembers(t, tree, alice, bob, true)
	f.remembers(t, tree, alice, olena, false)

	// A refused union changes nothing, so the memory stays.
	if _, err := f.unite(t.Context(), tree, alice, bob, "wrong"); err != genealogy.ErrUnionKindMalformed {
		t.Errorf("wrong kind: %v, want %v", err, genealogy.ErrUnionKindMalformed)
	}
	f.remembers(t, tree, alice, bob, true)

	again := f.united(t, tree, bob, alice, "")
	f.remembers(t, tree, alice, bob, false)
	// The union that was added again is now the last one.
	f.hasUnions(t, tree, alice, other, again)
}

// MAP-009
func TestMAP009KindOfAUnionIsSetChangedAndCleared(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony := f.someone(t, tree, ""), f.someone(t, tree, "")
	before := f.united(t, tree, ann, antony, "")
	seen := []genealogy.Union{before}
	for _, tt := range []struct {
		kind    string
		version int64
	}{{"marriage", 1}, {"civil_partnership", 2}, {"", 0}, {"living_together", 1}} {
		got, err := f.changeUnion(t.Context(), tree, before, tt.kind)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != before.ID || got.Partners != before.Partners {
			t.Errorf("union = %+v, want the same people as in %+v", got, before)
		}
		if tt.kind == "" && got.Kind != nil || tt.kind != "" && (got.Kind == nil || string(got.Kind.Value) != tt.kind || got.Kind.Version != tt.version) {
			t.Errorf("kind = %+v, want %+v", got.Kind, tt)
		}
		f.hasUnions(t, tree, ann, got)
		before = got
		seen = append(seen, got)
	}
	// The last kind has the version 1 again, as the first one had, but it is another claim.
	current := seen[len(seen)-1]
	for _, old := range seen[:len(seen)-1] {
		// The kind can be the current one, or wrong, but the user must first see the newer value.
		for _, kind := range []string{"marriage", "living_together", "wrong", ""} {
			if got, err := f.changeUnion(t.Context(), tree, old, kind); err != genealogy.ErrChanged || !reflect.DeepEqual(got, current) {
				t.Errorf("change to %q = %+v, %v, want %+v and %v", kind, got, err, current, genealogy.ErrChanged)
			}
		}
		if got, err := f.separate(t.Context(), tree, old); err != genealogy.ErrChanged || !reflect.DeepEqual(got, current) {
			t.Errorf("delete = %+v, %v, want %+v and %v", got, err, current, genealogy.ErrChanged)
		}
	}
	f.hasUnions(t, tree, ann, current)
	f.remembers(t, tree, ann, antony, false)
}

// MAP-006
func TestMAP006EveryChangeOfAUnionHasOneRecordWithTheValueBefore(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony := f.someone(t, tree, ""), f.someone(t, tree, "")
	change := func(seen genealogy.Union, kind string) genealogy.Union {
		t.Helper()
		got, err := f.changeUnion(t.Context(), tree, seen, kind)
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	union := f.united(t, tree, ann, antony, "")
	marriage := change(union, "marriage")
	partnership := change(marriage, "civil_partnership")
	cleared := change(partnership, "")
	living := change(cleared, "living_together")
	// The same kind again is not a change, and a refused command has no record.
	change(living, "living_together")
	if _, err := f.changeUnion(t.Context(), tree, living, "wrong"); err != genealogy.ErrUnionKindMalformed {
		t.Errorf("wrong kind: %v, want %v", err, genealogy.ErrUnionKindMalformed)
	}
	if _, err := f.unite(t.Context(), tree, antony, ann, ""); err != genealogy.ErrUnionExists {
		t.Errorf("second union: %v, want %v", err, genealogy.ErrUnionExists)
	}
	if _, err := f.separate(t.Context(), tree, living); err != nil {
		t.Fatal(err)
	}
	again := f.united(t, tree, ann, antony, "")
	if _, err := f.separate(t.Context(), tree, again); err != nil {
		t.Fatal(err)
	}

	partners := []any{union.Partners[0].String(), union.Partners[1].String()}
	kindBefore := func(version float64, value string) map[string]any {
		return map[string]any{"union": union.ID.String(), "status": "open", "version": version, "value": value}
	}
	want := []record{
		{f.user, "add_person", ann, nil},
		{f.user, "add_person", antony, nil},
		{f.user, "add_union", union.ID, nil},
		{f.user, "set_union_kind", marriage.Kind.ID, nil},
		{f.user, "change_union_kind", marriage.Kind.ID, kindBefore(1, "marriage")},
		{f.user, "clear_union_kind", marriage.Kind.ID, kindBefore(2, "civil_partnership")},
		{f.user, "set_union_kind", living.Kind.ID, nil},
		{f.user, "delete_union", union.ID, map[string]any{"partners": partners, "kind": map[string]any{
			"id": living.Kind.ID.String(), "status": "open", "version": 1.0, "value": "living_together"}}},
		{f.user, "add_union", again.ID, nil},
		{f.user, "delete_union", again.ID, map[string]any{"partners": partners}},
	}
	if got := f.recordsOf(t, tree); !reflect.DeepEqual(got, want) {
		t.Errorf("records = %+v, want %+v", got, want)
	}
}

// MAP-006
func TestMAP006NoUnionIsChangedWithoutTheRecord(t *testing.T) {
	f := open(t)
	tree := f.tree(t)
	ann, antony, bob := f.someone(t, tree, ""), f.someone(t, tree, ""), f.someone(t, tree, "")
	union := f.united(t, tree, ann, antony, "marriage")
	f.execute(t, "ALTER TABLE nothlir.changes RENAME TO broken")
	if _, err := f.unite(t.Context(), tree, ann, bob, ""); err == nil {
		t.Error("adding a union gave no error")
	}
	if _, err := f.changeUnion(t.Context(), tree, union, ""); err == nil {
		t.Error("changing a kind gave no error")
	}
	if _, err := f.separate(t.Context(), tree, union); err == nil {
		t.Error("deleting a union gave no error")
	}
	f.hasUnions(t, tree, ann, union)
	f.remembers(t, tree, ann, antony, false)
}

// MAP-003
func TestMAP003OnlyAMemberChangesAUnionOfThisTree(t *testing.T) {
	f := open(t)
	own, another := f.tree(t), f.tree(t)
	ann, antony := f.someone(t, own, ""), f.someone(t, own, "")
	union := f.united(t, own, ann, antony, "marriage")
	wrong := "wrong"
	for _, tt := range []struct {
		name           string
		user, tree, id shared.ID
	}{
		{"stranger", shared.NewID(), own, union.ID},
		{"another tree", f.user, another, union.ID},
		{"unknown union", f.user, own, shared.NewID()},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := f.people.ChangeUnionKind(t.Context(), tt.user, tt.tree, tt.id, seenKind(union), &wrong); err != genealogy.ErrNotFound {
				t.Errorf("change: %v, want %v", err, genealogy.ErrNotFound)
			}
			if _, err := f.people.DeleteUnion(t.Context(), tt.user, tt.tree, tt.id, seenKind(union)); err != genealogy.ErrNotFound {
				t.Errorf("delete: %v, want %v", err, genealogy.ErrNotFound)
			}
		})
	}
	f.hasUnions(t, own, ann, union)
}
