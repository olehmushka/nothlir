package trees_test

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/shared"
	"github.com/olehmushka/nothlir/server/internal/trees"
)

// memory keeps trees without a database.
type memory map[shared.ID]trees.Tree

func (m memory) Add(_ context.Context, tree trees.Tree) error {
	m[tree.ID] = tree
	return nil
}

func (m memory) Tree(_ context.Context, id shared.ID) (trees.Tree, error) {
	tree, ok := m[id]
	if !ok {
		return trees.Tree{}, trees.ErrNotFound
	}
	return tree, nil
}

func (m memory) TreesOf(_ context.Context, user shared.ID) ([]trees.Tree, error) {
	var list []trees.Tree
	for _, tree := range m {
		if tree.Owner == user {
			list = append(list, tree)
		}
	}
	return list, nil
}

func (m memory) TreeForChange(ctx context.Context, id shared.ID) (trees.Tree, error) {
	return m.Tree(ctx, id)
}

func (m memory) Save(ctx context.Context, tree trees.Tree) error {
	return m.Add(ctx, tree)
}

// records keeps the recorded changes without a database.
type records []trees.Change

func (r *records) Record(_ context.Context, change trees.Change) error {
	*r = append(*r, change)
	return nil
}

// atOnce runs the work without a transaction. The tests of the adapter prove that a real one works.
type atOnce struct{}

func (atOnce) InTransaction(ctx context.Context, work func(context.Context) error) error {
	return work(ctx)
}

func serviceWith(store memory) *trees.Service {
	return trees.NewService(store, &records{}, atOnce{})
}

func second(code string) *string { return &code }

// TRE-001
func TestTRE001TheUserWhoCreatesATreeIsItsOwner(t *testing.T) {
	service := serviceWith(memory{})
	user := shared.NewID()
	created, err := service.Create(t.Context(), user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	if created.Owner != user {
		t.Errorf("owner = %s, want %s", created.Owner, user)
	}
	got, err := service.Get(t.Context(), user, created.ID)
	if err != nil || got != created {
		t.Errorf("tree = %v, %v, want %v", got, err, created)
	}
}

// TRE-008
func TestTRE008TheLocalUserIsAlwaysTheSame(t *testing.T) {
	// The ID is in databases of users, so it can never change.
	const want = "019b76da-a800-7c3e-9f41-6d2b8e05a713"
	user, err := trees.LocalUser{}.CurrentUser(t.Context())
	if err != nil || user.String() != want {
		t.Errorf("user = %s, %v, want %s", user, err, want)
	}
}

func TestNewTree(t *testing.T) {
	tests := []struct {
		name, tree, main string
		second           *string
		want             error
	}{
		{"one language", "Koval", "uk", nil, nil},
		{"two languages", "Koval", "uk", second("en"), nil},
		{"languages that the interface does not have", "Koval", "yi", second("rue"), nil},
		{"empty name", "", "uk", nil, trees.ErrNameEmpty},
		{"name of spaces", " \t\u00a0", "uk", nil, trees.ErrNameEmpty},
		{"equal languages", "Koval", "uk", second("uk"), trees.ErrLanguagesEqual},
		{"no main language", "Koval", "", nil, trees.ErrLanguageMalformed},
		{"empty second language", "Koval", "uk", second(""), trees.ErrLanguageMalformed},
		{"malformed second language", "Koval", "uk", second("e"), trees.ErrLanguageMalformed},
		{"name of a language", "Koval", "Ukrainian", nil, trees.ErrLanguageMalformed},
		{"large letters", "Koval", "UK", nil, trees.ErrLanguageMalformed},
		{"other letters", "Koval", "ук", nil, trees.ErrLanguageMalformed},
		{"new line", "Koval", "uk\n", nil, trees.ErrLanguageMalformed},
	}
	for _, tt := range tests {
		t.Run("TRE-009 "+tt.name, func(t *testing.T) {
			store := memory{}
			tree, err := serviceWith(store).Create(t.Context(), shared.NewID(), tt.tree, tt.main, tt.second)
			if !errors.Is(err, tt.want) {
				t.Fatalf("error = %v, want %v", err, tt.want)
			}
			if err != nil {
				if len(store) != 0 {
					t.Error("a refused tree was saved")
				}
				return
			}
			if string(tree.MainLanguage) != tt.main || (tree.SecondLanguage == nil) != (tt.second == nil) {
				t.Errorf("tree = %+v", tree)
			}
			if tt.second != nil && string(*tree.SecondLanguage) != *tt.second {
				t.Errorf("second language = %s, want %s", *tree.SecondLanguage, *tt.second)
			}
		})
	}
}

func TestSpacesAroundTheNameAreRemoved(t *testing.T) {
	tree, err := serviceWith(memory{}).Create(t.Context(), shared.NewID(), "  Family Koval ", "uk", nil)
	if err != nil || tree.Name != "Family Koval" {
		t.Errorf("name = %q, %v", tree.Name, err)
	}
}

// MAP-003
func TestMAP003OnlyAMemberHasAccess(t *testing.T) {
	service := serviceWith(memory{})
	owner, stranger := shared.NewID(), shared.NewID()
	tree, err := service.Create(t.Context(), owner, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	var access trees.Access = service
	tests := []struct {
		name       string
		user, tree shared.ID
		want       bool
	}{
		{"owner", owner, tree.ID, true},
		{"stranger", stranger, tree.ID, false},
		{"tree that does not exist", owner, shared.NewID(), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := access.MayRead(t.Context(), tt.user, tt.tree); err != nil || got != tt.want {
				t.Errorf("may read = %v, %v, want %v", got, err, tt.want)
			}
			if got, err := access.MayChange(t.Context(), tt.user, tt.tree); err != nil || got != tt.want {
				t.Errorf("may change = %v, %v, want %v", got, err, tt.want)
			}
			_, err := service.Get(t.Context(), tt.user, tt.tree)
			if tt.want && err != nil || !tt.want && err != trees.ErrNotFound {
				t.Errorf("get: error = %v", err)
			}
		})
	}
}

// MAP-006
func TestMAP006CreatingAndChangingEachWriteOneRecord(t *testing.T) {
	changes := &records{}
	service := trees.NewService(memory{}, changes, atOnce{})
	user := shared.NewID()
	created, err := service.Create(t.Context(), user, "Koval", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	changed, err := service.Change(t.Context(), user, created.ID, created.Version, "Melnyk", "uk", nil)
	if err != nil {
		t.Fatal(err)
	}
	if changed.Name != "Melnyk" || changed.Version <= created.Version {
		t.Errorf("changed tree = %+v", changed)
	}
	want := records{
		{Tree: created.ID, User: user, Command: "create_tree"},
		{Tree: created.ID, User: user, Command: "change_tree", Before: &created},
	}
	if !reflect.DeepEqual(*changes, want) {
		t.Errorf("records = %+v, want %+v", *changes, want)
	}
}

// MAP-006
func TestMAP006SavingTheSameValuesIsNotAChange(t *testing.T) {
	changes := &records{}
	service := trees.NewService(memory{}, changes, atOnce{})
	user := shared.NewID()
	created, err := service.Create(t.Context(), user, "Koval", "uk", second("en"))
	if err != nil {
		t.Fatal(err)
	}
	same, err := service.Change(t.Context(), user, created.ID, created.Version, " Koval ", "uk", second("en"))
	if err != nil || !reflect.DeepEqual(same, created) {
		t.Errorf("tree = %+v, %v, want %+v", same, err, created)
	}
	if len(*changes) != 1 {
		t.Errorf("records = %+v, want only the creation", *changes)
	}
}

func TestRefusedChangeSavesNothing(t *testing.T) {
	owner := shared.NewID()
	tests := []struct {
		name       string
		user       shared.ID
		oldVersion bool
		tree, main string
		second     *string
		want       error
	}{
		{"MAP-009 old version", owner, true, "Melnyk", "uk", nil, trees.ErrChanged},
		{"MAP-003 stranger", shared.NewID(), false, "Melnyk", "uk", nil, trees.ErrNotFound},
		{"MAP-003 stranger with an old version", shared.NewID(), true, "Melnyk", "uk", nil, trees.ErrNotFound},
		{"empty name", owner, false, " ", "uk", nil, trees.ErrNameEmpty},
		{"TRE-009 malformed language", owner, false, "Koval", "u", nil, trees.ErrLanguageMalformed},
		{"TRE-009 equal languages", owner, false, "Koval", "uk", second("uk"), trees.ErrLanguagesEqual},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, changes := memory{}, &records{}
			service := trees.NewService(store, changes, atOnce{})
			created, err := service.Create(t.Context(), owner, "Koval", "uk", nil)
			if err != nil {
				t.Fatal(err)
			}
			version := created.Version
			if tt.oldVersion {
				version--
			}
			got, err := service.Change(t.Context(), tt.user, created.ID, version, tt.tree, tt.main, tt.second)
			if !errors.Is(err, tt.want) {
				t.Errorf("error = %v, want %v", err, tt.want)
			}
			// Only a member may see the current tree.
			if want := (trees.Tree{}); tt.want != trees.ErrChanged && got != want {
				t.Errorf("tree = %+v, want none", got)
			}
			if tt.want == trees.ErrChanged && got != created {
				t.Errorf("tree = %+v, want the current one %+v", got, created)
			}
			if store[created.ID] != created || len(*changes) != 1 {
				t.Errorf("saved %+v and %d records", store[created.ID], len(*changes))
			}
		})
	}
}
