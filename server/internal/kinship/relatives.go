package kinship

import (
	"context"
	"slices"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// relativesLimit is how many links away from the person the answer has to look. The other birth parent of a half-sibling is
// three links away: up, down and up again.
const relativesLimit = 3

// Parent is a parent of someone, with all links between the two. One person can be linked in more than one way (ONT-020).
type Parent struct {
	Person shared.ID
	Links  []Parentage
}

// Partner is the other person of a union.
type Partner struct {
	Person shared.ID
	Union  Union
}

// Child is a child of the person who was asked about.
type Child struct {
	Person shared.ID
	// Links go from the child to the person who was asked about.
	Links []Parentage
	// OtherParents can be partners of the person or not.
	OtherParents []Parent
}

// SharedParent is a parent of two people.
type SharedParent struct {
	Person shared.ID
	// Birth says that this is a birth parent of both.
	Birth bool
}

// Sibling is someone who shares at least one parent with the person who was asked about, by links of any kind. With two
// shared birth parents, the two are full siblings. With one, they are half-siblings, or it is unknown if a birth parent is
// missing (KIN-004).
type Sibling struct {
	Person        shared.ID
	SharedParents []SharedParent
	// BirthParentMissing says that at least one of the two has fewer than two birth parents in the tree.
	BirthParentMissing bool
}

// Relatives are the nearest people of one person. The same person can be in more than one list.
type Relatives struct {
	// People has everyone from the other lists once. The person who was asked about is the first.
	People  []Person
	Parents []Parent
	// Partners are in the order in which the unions were added.
	Partners []Partner
	Children []Child
	Siblings []Sibling
}

// Relatives returns the parents, partners, children, brothers and sisters of a person. It returns ErrNotFound if the person
// is not in the tree, and also if the user may not read the tree.
func (s *Service) Relatives(ctx context.Context, user, tree, person shared.ID) (Relatives, error) {
	family, err := s.around(ctx, user, tree, person, relativesLimit)
	if err != nil {
		return Relatives{}, err
	}
	return family.relatives(person), nil
}

// relatives finds the relatives of a person in a family that has everyone within three links of them.
func (f Family) relatives(person shared.ID) Relatives {
	// Each list is in the order of the links.
	parents := map[shared.ID][]Parent{}
	childrenOf := map[shared.ID][]shared.ID{}
	for _, link := range f.Parentages {
		known := parents[link.Child]
		if at := parentAt(known, link.Parent); at >= 0 {
			known[at].Links = append(known[at].Links, link)
			continue
		}
		parents[link.Child] = append(known, Parent{Person: link.Parent, Links: []Parentage{link}})
		childrenOf[link.Parent] = append(childrenOf[link.Parent], link.Child)
	}

	relatives := Relatives{Parents: parents[person]}
	for _, union := range f.Unions {
		if at := slices.Index(union.Partners[:], person); at >= 0 {
			relatives.Partners = append(relatives.Partners, Partner{Person: union.Partners[1-at], Union: union})
		}
	}
	for _, id := range childrenOf[person] {
		child := Child{Person: id}
		for _, parent := range parents[id] {
			if parent.Person == person {
				child.Links = parent.Links
			} else {
				child.OtherParents = append(child.OtherParents, parent)
			}
		}
		relatives.Children = append(relatives.Children, child)
	}
	seen := map[shared.ID]bool{person: true}
	for _, parent := range parents[person] {
		for _, id := range childrenOf[parent.Person] {
			if !seen[id] {
				seen[id] = true
				relatives.Siblings = append(relatives.Siblings, newSibling(id, parents[person], parents[id]))
			}
		}
	}
	relatives.People = f.named(person, relatives)
	return relatives
}

// newSibling compares the parents of a person with those of their sibling.
func newSibling(id shared.ID, parents, others []Parent) Sibling {
	sibling := Sibling{Person: id, BirthParentMissing: birthParents(parents) < 2 || birthParents(others) < 2}
	for _, parent := range parents {
		if at := parentAt(others, parent.Person); at >= 0 {
			sibling.SharedParents = append(sibling.SharedParents, SharedParent{
				Person: parent.Person, Birth: parent.isBirth() && others[at].isBirth(),
			})
		}
	}
	return sibling
}

// named returns the person and everyone in the lists, each one once.
func (f Family) named(person shared.ID, relatives Relatives) []Person {
	isNamed := map[shared.ID]bool{person: true}
	for _, parent := range relatives.Parents {
		isNamed[parent.Person] = true
	}
	for _, partner := range relatives.Partners {
		isNamed[partner.Person] = true
	}
	for _, child := range relatives.Children {
		isNamed[child.Person] = true
		for _, parent := range child.OtherParents {
			isNamed[parent.Person] = true
		}
	}
	// Their shared parents are also parents of the person.
	for _, sibling := range relatives.Siblings {
		isNamed[sibling.Person] = true
	}
	var people []Person
	for _, someone := range f.People {
		if isNamed[someone.ID] {
			people = append(people, someone)
		}
	}
	return people
}

func (p Parent) isBirth() bool {
	return slices.ContainsFunc(p.Links, func(link Parentage) bool { return link.Kind == BirthParent })
}

func birthParents(parents []Parent) int {
	count := 0
	for _, parent := range parents {
		if parent.isBirth() {
			count++
		}
	}
	return count
}

func parentAt(parents []Parent, person shared.ID) int {
	return slices.IndexFunc(parents, func(parent Parent) bool { return parent.Person == person })
}
