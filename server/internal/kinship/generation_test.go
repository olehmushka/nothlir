package kinship_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/olehmushka/nothlir/server/internal/kinship"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// family is written with names, so that a test reads like the spec.
type family struct {
	// parentages are the kind, the parent and the child.
	parentages [][3]string
	unions     [][2]string
}

// generations returns the generation of each person around the centre, by name. It fails the test if a birth parent is not
// above the child.
func (f family) generations(t *testing.T, centre string) map[string]int {
	t.Helper()
	ids, names := map[string]shared.ID{}, map[shared.ID]string{}
	around := kinship.Family{}
	idOf := func(name string) shared.ID {
		if _, ok := ids[name]; !ok {
			ids[name] = shared.NewID()
			names[ids[name]] = name
			around.People = append(around.People, kinship.Person{ID: ids[name]})
		}
		return ids[name]
	}
	idOf(centre)
	for _, link := range f.parentages {
		around.Parentages = append(around.Parentages, kinship.Parentage{
			ID: shared.NewID(), Kind: kinship.ParentageKind(link[0]), Parent: idOf(link[1]), Child: idOf(link[2]),
		})
	}
	for _, union := range f.unions {
		around.Unions = append(around.Unions, kinship.Union{ID: shared.NewID(), Partners: [2]shared.ID{idOf(union[0]), idOf(union[1])}})
	}
	service := kinship.NewService(answers{family: around, mayRead: true}, answers{mayRead: true})
	view, err := service.TreeView(t.Context(), shared.NewID(), shared.NewID(), ids[centre])
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]int{}
	for _, person := range view.People {
		got[names[person.ID]] = person.Generation
	}
	for _, link := range f.parentages {
		if kind := kinship.ParentageKind(link[0]); (kind == kinship.BirthParent || kind == kinship.GeneticParent) && got[link[1]] >= got[link[2]] {
			t.Errorf("around %s: the parent %s is in %d, and the child %s in %d", centre, link[1], got[link[1]], link[2], got[link[2]])
		}
	}
	return got
}

func (f family) has(t *testing.T, centre string, want map[string]int) {
	t.Helper()
	if got := f.generations(t, centre); !maps.Equal(got, want) {
		t.Errorf("around %s: generations = %v, want %v", centre, got, want)
	}
}

// KIN-029
func TestKIN029ParentsAreAboveAndChildrenBelowTheChosenPerson(t *testing.T) {
	f := family{
		parentages: [][3]string{
			{"birth", "Alice", "Ann"}, {"genetic", "Bob", "Ann"}, {"birth", "Olha", "Alice"}, {"birth", "Alice", "Chen"},
			{"birth", "Ann", "Leo"}, {"birth", "Leo", "Maya"}, {"birth", "Emma", "David"},
		},
		unions: [][2]string{{"Ann", "David"}},
	}
	around := map[string]int{"Olha": -2, "Alice": -1, "Bob": -1, "Emma": -1, "Ann": 0, "David": 0, "Chen": 0, "Leo": 1, "Maya": 2}
	f.has(t, "Ann", around)
	// Around another person, everyone moves by the same number of rows.
	for centre, generation := range around {
		want := map[string]int{}
		for name, other := range around {
			want[name] = other - generation
		}
		f.has(t, centre, want)
	}
}

// KIN-029: the example of the requirement. Alice is two rows above her son Bob, because he is in the row of Nina.
func TestKIN029UncleAndNieceAsACoupleAreInOneRow(t *testing.T) {
	f := family{
		parentages: [][3]string{{"birth", "Alice", "Bob"}, {"birth", "Alice", "Chen"}, {"birth", "Chen", "Nina"}},
		unions:     [][2]string{{"Bob", "Nina"}},
	}
	f.has(t, "Alice", map[string]int{"Alice": 0, "Chen": 1, "Bob": 2, "Nina": 2})
	f.has(t, "Bob", map[string]int{"Alice": -2, "Chen": -1, "Bob": 0, "Nina": 0})
	f.has(t, "Chen", map[string]int{"Alice": -1, "Chen": 0, "Bob": 1, "Nina": 1})
	f.has(t, "Nina", map[string]int{"Alice": -2, "Chen": -1, "Bob": 0, "Nina": 0})
}

// KIN-029: partners are in one row only when this is possible.
func TestKIN029PartnerWhoIsAnAncestorStaysAbove(t *testing.T) {
	family{
		parentages: [][3]string{{"birth", "Alice", "Bob"}, {"birth", "Bob", "Chen"}},
		unions:     [][2]string{{"Alice", "Chen"}},
	}.has(t, "Chen", map[string]int{"Alice": -2, "Bob": -1, "Chen": 0})
	// Each couple alone could be in one row, but not both. The one that is nearer to the centre is.
	family{
		parentages: [][3]string{{"birth", "Ann", "Bob"}, {"birth", "Chen", "David"}},
		unions:     [][2]string{{"Ann", "David"}, {"Bob", "Chen"}},
	}.has(t, "Ann", map[string]int{"Ann": 0, "David": 0, "Bob": 1, "Chen": -1})
}

// KIN-029
func TestKIN029OtherKindsOfParentageDoNotDecideTheRow(t *testing.T) {
	// A grandmother adopts her grandchild, and a brother is the guardian of his sister.
	family{parentages: [][3]string{
		{"adoptive", "Olha", "Ann"}, {"birth", "Alice", "Ann"}, {"birth", "Olha", "Alice"}, {"birth", "Alice", "Chen"}, {"guardian", "Chen", "Ann"},
	}}.has(t, "Ann", map[string]int{"Ann": 0, "Alice": -1, "Olha": -2, "Chen": 0})
	// When nothing else says where someone is, the parent is above and the child is below. Their own families follow them.
	family{
		parentages: [][3]string{
			{"adoptive", "Emma", "Ann"}, {"birth", "Olena", "Emma"}, {"birth", "Emma", "Leo"}, {"foster", "Ann", "Maya"}, {"birth", "Maya", "Nina"},
		},
		unions: [][2]string{{"Emma", "Kevin"}},
	}.has(t, "Ann", map[string]int{"Ann": 0, "Emma": -1, "Kevin": -1, "Olena": -2, "Leo": 0, "Maya": 1, "Nina": 2})
}

// ONT-022 allows a circle through other links than birth and genetic ones.
func TestONT022CalculationEndsWithACircle(t *testing.T) {
	adoptive := family{parentages: [][3]string{{"adoptive", "Ann", "Bob"}, {"adoptive", "Bob", "Ann"}}}
	if got := adoptive.generations(t, "Ann"); len(got) != 2 || got["Ann"] != 0 {
		t.Errorf("generations = %v, want Ann in 0 and Bob", got)
	}
	// A circle of birth links is refused when it is entered. If there is one in spite of this, the answer must still come.
	id := shared.NewID()
	other := shared.NewID()
	broken := kinship.Family{
		People: []kinship.Person{{ID: id}, {ID: other}},
		Parentages: []kinship.Parentage{
			{ID: shared.NewID(), Kind: kinship.BirthParent, Child: id, Parent: other},
			{ID: shared.NewID(), Kind: kinship.BirthParent, Child: other, Parent: id},
		},
		Unions: []kinship.Union{{ID: shared.NewID(), Partners: [2]shared.ID{id, other}}},
	}
	view, err := kinship.NewService(answers{family: broken}, answers{mayRead: true}).TreeView(t.Context(), shared.NewID(), shared.NewID(), id)
	if err != nil || len(view.People) != 2 || view.People[0].Generation != 0 {
		t.Errorf("view = %+v, %v, want two people with the first one in 0", view, err)
	}
}

// KIN-029: the same rules hold in families where relatives marry often.
func TestKIN029BirthParentIsAlwaysAbove(t *testing.T) {
	random := newRandom()
	for range 300 {
		var f family
		var names []string
		for i := range 40 {
			names = append(names, string(rune('A'+i)))
		}
		// A parent always comes before the child in the list, so there is no circle. Anyone can be a partner of anyone.
		for i, child := range names[1:] {
			f.parentages = append(f.parentages, [3]string{"birth", names[random.IntN(i+1)], child})
			if parent := names[random.IntN(i+1)]; random.IntN(2) == 0 {
				f.parentages = append(f.parentages, [3]string{"genetic", parent, child})
			}
			if partner := names[random.IntN(len(names))]; partner != child && random.IntN(3) == 0 {
				f.unions = append(f.unions, [2]string{child, partner})
			}
		}
		centre := names[random.IntN(len(names))]
		got := f.generations(t, centre)
		if got[centre] != 0 || len(got) != len(names) {
			t.Fatalf("%d people with %s in %d, want %d with 0", len(got), centre, got[centre], len(names))
		}
		// No row in the middle is empty.
		rows := slices.Sorted(maps.Values(got))
		for i := range rows[1:] {
			if rows[i+1]-rows[i] > 1 {
				t.Fatalf("rows = %v, and there is an empty one", rows)
			}
		}
	}
}
