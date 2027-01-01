package measure_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

func parentages(child int, parents ...int) []invent.Object {
	var objects []invent.Object
	for _, parent := range parents {
		objects = append(objects, invent.Parentage{Child: child, Parent: parent, Kind: "birth"})
	}
	return objects
}

// checkReads loads people with the numbers from 1 to the number of names, and the links between them. Then it compares the
// people in each answer with the wanted ones. Each list is in the order of the alphabet.
func checkReads(t *testing.T, names []string, links []invent.Object, tests []wantedRead) {
	t.Helper()
	var objects []invent.Object
	nameOf := map[shared.ID]string{}
	for i, name := range names {
		objects = append(objects, villager(i+1, name+"-uk", "Example-uk", name, "Example"))
		nameOf[measure.UUID(i+1)] = name
	}
	withPeople(t, append(objects, links...), func(ctx context.Context, people *measure.People) {
		for _, tt := range tests {
			found, _, err := people.Read(ctx, tt.kind, tt.centre)
			if err != nil {
				t.Errorf("%s, %s: %v", tt.kind, names[tt.centre-1], err)
				continue
			}
			var got []string
			for _, id := range found {
				got = append(got, nameOf[id])
			}
			slices.Sort(got)
			if !slices.Equal(got, tt.want) {
				t.Errorf("%s, %s: got %v, want %v", tt.kind, names[tt.centre-1], got, tt.want)
			}
		}
	})
}

type wantedRead struct {
	kind   measure.Kind
	centre int
	want   []string
}

// KIN-020, KIN-022, ONT-027: the two families are joined twice. Fay and Gil share all four grandparents, and Hal is their
// child, so there is more than one path to most people. Ann has a child with each of her two partners.
func TestKIN020KIN022ReadsGiveTheRightPeopleOnce(t *testing.T) {
	const (
		alice = iota + 1
		bob
		kevin
		elizabeth
		chen
		ann
		antony
		nicole
		david
		fay
		gil
		hal
		ida
	)
	names := []string{
		"Alice", "Bob", "Kevin", "Elizabeth", "Chen", "Ann", "Antony", "Nicole", "David", "Fay", "Gil", "Hal", "Ida",
	}
	links := []invent.Object{
		invent.Union{Partners: [2]int{alice, bob}}, invent.Union{Partners: [2]int{kevin, elizabeth}},
		invent.Union{Partners: [2]int{chen, nicole}}, invent.Union{Partners: [2]int{ann, david}},
		// The larger number is first here, but the table wants the smaller ID first.
		invent.Union{Partners: [2]int{antony, ann}},
	}
	for _, more := range [][]invent.Object{
		parentages(chen, alice, bob), parentages(ann, alice, bob),
		parentages(antony, kevin, elizabeth), parentages(nicole, kevin, elizabeth),
		parentages(fay, chen, nicole), parentages(gil, ann, antony), parentages(hal, fay, gil), parentages(ida, ann, david),
	} {
		links = append(links, more...)
	}
	everybody := slices.Sorted(slices.Values(names))
	checkReads(t, names, links, []wantedRead{
		{measure.TreeView, ann, everybody},
		// Nicole and Fay are four links away from David.
		{measure.TreeView, david, []string{
			"Alice", "Ann", "Antony", "Bob", "Chen", "David", "Elizabeth", "Gil", "Hal", "Ida", "Kevin",
		}},
		{measure.FourGenerations, david, everybody},
		{measure.Relatives, ann, []string{"Alice", "Ann", "Antony", "Bob", "Chen", "David", "Gil", "Ida"}},
		{measure.Relatives, david, []string{"Ann", "David", "Ida"}},
		{measure.Relatives, hal, []string{"Fay", "Gil", "Hal"}},
	})
}

// MAP-007: four generations are measured, also when the page shows fewer.
func TestMAP007FourGenerationsStopAfterFour(t *testing.T) {
	// A is the parent of B, B is the parent of C, and so on.
	names := strings.Split("ABCDEFGHIJK", "")
	var links []invent.Object
	for i := 2; i <= len(names); i++ {
		links = append(links, parentages(i, i-1)...)
	}
	checkReads(t, names, links, []wantedRead{
		{measure.FourGenerations, 6, strings.Split("BCDEFGHIJ", "")},
		{measure.TreeView, 6, strings.Split("CDEFGHI", "")},
		{measure.Relatives, 6, strings.Split("EFG", "")},
	})
}

func TestSummarize(t *testing.T) {
	var times []time.Duration
	for i := range 200 {
		times = append(times, time.Duration(200-i)*time.Millisecond)
	}
	want := measure.Summary{Middle: 100 * time.Millisecond, P95: 190 * time.Millisecond, Slowest: 200 * time.Millisecond}
	if got := measure.Summarize(times); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// MAP-007: the slowest read must take under one second. Exactly one second is too slow.
func TestCheckLimit(t *testing.T) {
	if err := (measure.Summary{Slowest: time.Second - 1}).Check(time.Second); err != nil {
		t.Errorf("just under the limit: %v", err)
	}
	if err := (measure.Summary{Slowest: time.Second}).Check(time.Second); !errors.Is(err, measure.ErrTooSlow) {
		t.Errorf("at the limit: error = %v, want %v", err, measure.ErrTooSlow)
	}
}

// D0008: the same number always gives the same UUIDv7, and two numbers never give the same one.
func TestUUID(t *testing.T) {
	seen := map[[16]byte]int{}
	for number := range 100_000 {
		id := measure.UUID(number)
		if id != measure.UUID(number) {
			t.Fatalf("%d gives two different UUIDs", number)
		}
		if other, ok := seen[id]; ok {
			t.Fatalf("%d and %d give the same UUID", number, other)
		}
		seen[id] = number
		if id[6]>>4 != 7 || id[8]>>6 != 0b10 {
			t.Fatalf("%d gives %x, which is not a UUIDv7", number, id)
		}
	}
}
