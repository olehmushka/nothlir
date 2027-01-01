package kinship

import (
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// row is some people who must have the same generation. People are numbers here: their indexes in Family.People.
type row struct {
	people []int
	// parents and children are linked to someone in the row by a birth or genetic parentage.
	parents, children []int
	generation        int
	isPlaced          bool
}

// rows are the rows of a family while the generations are calculated.
type rows struct {
	// of has the row of each person. Partners share one.
	of []*row
}

// generations returns the generation of each person, in the order of f.People. The first person is in 0 (KIN-029).
//
// First, partners are put into one row, when this is possible. Then the rows are placed one after another, starting with
// the one in the centre. A birth or genetic parent is always above the child, and as near as the other links allow.
func (f Family) generations() []int {
	index := make(map[shared.ID]int, len(f.People))
	all := rows{of: make([]*row, len(f.People))}
	for i, person := range f.People {
		index[person.ID] = i
		all.of[i] = &row{people: []int{i}}
	}
	// others are the links that do not decide the row.
	var others []Parentage
	for _, link := range f.Parentages {
		if link.Kind != BirthParent && link.Kind != GeneticParent {
			others = append(others, link)
			continue
		}
		child, parent := index[link.Child], index[link.Parent]
		all.of[child].parents = append(all.of[child].parents, parent)
		all.of[parent].children = append(all.of[parent].children, child)
	}
	for _, union := range f.Unions {
		all.join(all.of[index[union.Partners[0]]], all.of[index[union.Partners[1]]])
	}

	if len(f.People) > 0 {
		all.of[0].place(0)
	}
	childrenFirst := all.childrenFirst()
	all.placeRelatives(childrenFirst)
	// Some people are reached only through other links, such as an adoptive one. Nothing else says where they are, so such a
	// parent is one row above the child too. Each time, their own relatives follow them.
	for {
		next := slices.IndexFunc(others, func(link Parentage) bool {
			return all.of[index[link.Child]].isPlaced != all.of[index[link.Parent]].isPlaced
		})
		if next < 0 {
			break
		}
		child, parent := all.of[index[others[next].Child]], all.of[index[others[next].Parent]]
		if child.isPlaced {
			parent.place(child.generation - 1)
		} else {
			child.place(parent.generation + 1)
		}
		all.placeRelatives(childrenFirst)
	}

	generations := make([]int, len(f.People))
	for i, row := range all.of {
		generations[i] = row.generation
	}
	return generations
}

func (r *row) place(generation int) {
	r.generation, r.isPlaced = generation, true
}

// join makes one row of two, unless someone in one of them is an ancestor of someone in the other.
func (r rows) join(one, other *row) {
	if one == other || r.leadsDown(one, other) || r.leadsDown(other, one) {
		return
	}
	one.people = append(one.people, other.people...)
	one.parents = append(one.parents, other.parents...)
	one.children = append(one.children, other.children...)
	for _, person := range other.people {
		r.of[person] = one
	}
}

// leadsDown says if steps to children, and to everyone in their rows, lead from one row to the other.
func (r rows) leadsDown(from, to *row) bool {
	seen, waiting := map[*row]bool{from: true}, []*row{from}
	for len(waiting) > 0 {
		last := waiting[len(waiting)-1]
		waiting = waiting[:len(waiting)-1]
		for _, child := range last.children {
			next := r.of[child]
			if next == to {
				return true
			}
			if !seen[next] {
				seen[next] = true
				waiting = append(waiting, next)
			}
		}
	}
	return false
}

// childrenFirst returns each row once, after all rows of its children.
func (r rows) childrenFirst() []*row {
	var sorted []*row
	seen := map[*row]bool{}
	var visit func(row *row)
	visit = func(row *row) {
		if seen[row] {
			return
		}
		seen[row] = true
		for _, child := range row.children {
			visit(r.of[child])
		}
		sorted = append(sorted, row)
	}
	for _, row := range r.of {
		visit(row)
	}
	return sorted
}

// placeRelatives places all rows that birth and genetic links connect to a placed one. It goes up to all ancestors, then
// down to all descendants of everyone placed, and again, until nobody is left.
//
// Going up, each row comes directly above its highest child. Going down, it comes directly below its lowest parent. This
// never breaks the order. A row that is placed on the way up has no placed parent, because the way down before it
// reached all descendants. And a row that is placed on the way down has no placed child, because the way up reached all
// ancestors.
func (r rows) placeRelatives(childrenFirst []*row) {
	for isChanged := true; isChanged; {
		isChanged = false
		for _, row := range childrenFirst {
			if generations := r.placed(row.children); !row.isPlaced && len(generations) > 0 {
				row.place(slices.Min(generations) - 1)
				isChanged = true
			}
		}
		for _, row := range slices.Backward(childrenFirst) {
			if generations := r.placed(row.parents); !row.isPlaced && len(generations) > 0 {
				row.place(slices.Max(generations) + 1)
				isChanged = true
			}
		}
	}
}

// placed returns the generations of those people who have one.
func (r rows) placed(people []int) []int {
	var generations []int
	for _, person := range people {
		if row := r.of[person]; row.isPlaced {
			generations = append(generations, row.generation)
		}
	}
	return generations
}
