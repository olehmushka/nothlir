// Package invent makes trees of invented people for tests of speed. Real data is never allowed there. Its types are only
// for tests. They are not the types of the domain.
package invent

import (
	"iter"
	"math/rand/v2"
)

const (
	// A larger tree has larger generations, not more of them.
	maxGenerations = 25
	// People marry inside a group of this many neighbours. So lines join again after some generations, as in a village.
	neighbours = 40
	// Parents live at most this many unions away from the place of the child. So groups mix a little.
	distance = 8
)

// Sex of a person.
type Sex string

// The invented people have one of these two.
const (
	Male   Sex = "male"
	Female Sex = "female"
)

// Object is a Person, a Parentage or a Union.
type Object interface{ object() }

// Person is an invented human. The IDs are 1, 2, 3 and so on.
type Person struct {
	ID        int        `json:"id"`
	Sex       Sex        `json:"sex"`
	NameForms []NameForm `json:"nameForms"`
}

// NameForm is the name of a person in one language.
type NameForm struct {
	Language  string `json:"language"`
	GivenName string `json:"givenName"`
	Surname   string `json:"surname"`
}

// Parentage links a child to one parent.
type Parentage struct {
	Child  int    `json:"child"`
	Parent int    `json:"parent"`
	Kind   string `json:"kind"`
}

// Union is two people as a couple.
type Union struct {
	Partners [2]int `json:"partners"`
}

func (Person) object()    {}
func (Parentage) object() {}
func (Union) object()     {}

// Tree gives the objects of an invented tree one by one. An object always comes after the people it points to. The same
// number of people and the same seed always give the same tree. Only two generations are in memory at a time.
func Tree(people int, seed uint64) iter.Seq[Object] {
	return func(yield func(Object) bool) {
		random := rand.New(rand.NewPCG(seed, 0))
		generations := min(max(people/neighbours, 1), maxGenerations)
		var couples []couple
		for generation := range generations {
			// Counting from the total makes the sizes add up to exactly the number of people.
			start, end := people*generation/generations, people*(generation+1)/generations
			members := make([]member, 0, end-start)
			for i := range end - start {
				m := born(random, start+i+1, couples, i*len(couples)/(end-start))
				if !m.yield(random, yield) {
					return
				}
				members = append(members, m)
			}
			couples = marry(random, members)
			for _, c := range couples {
				if !yield(Union{Partners: [2]int{c.man.id, c.woman.id}}) {
					return
				}
			}
		}
	}
}

// A member is what the next steps need to know about a person. An unknown parent is 0.
type member struct {
	id, father, mother int
	sex                Sex
	surname            word
}

type couple struct{ man, woman member }

// born makes a person. The parents are a couple near the given place in the list.
func born(random *rand.Rand, id int, couples []couple, place int) member {
	m := member{id: id, sex: Male, surname: pick(random, surnames)}
	if random.IntN(2) == 0 {
		m.sex = Female
	}
	// One person in 20 comes from another village, so the parents are not in the tree.
	if len(couples) == 0 || random.IntN(20) == 0 {
		return m
	}
	place += random.IntN(2*distance+1) - distance
	parents := couples[min(max(place, 0), len(couples)-1)]
	m.mother = parents.woman.id
	// ONT-020: one child in 20 has only one known parent.
	if random.IntN(20) == 0 {
		m.surname = parents.woman.surname
		return m
	}
	m.father, m.surname = parents.man.id, parents.man.surname
	return m
}

// yield gives the person and the links to the parents. It returns false when the reader wants no more.
func (m member) yield(random *rand.Rand, yield func(Object) bool) bool {
	given := pick(random, givenNames[m.sex])
	person := Person{ID: m.id, Sex: m.sex, NameForms: []NameForm{
		{Language: "uk", GivenName: given.uk, Surname: m.surname.uk},
		{Language: "en", GivenName: given.en, Surname: m.surname.en},
	}}
	if !yield(person) {
		return false
	}
	for _, parent := range []int{m.father, m.mother} {
		if parent != 0 && !yield(Parentage{Child: m.id, Parent: parent, Kind: "birth"}) {
			return false
		}
	}
	return true
}

// marry makes the couples of one generation. In each group, man i can marry woman i and woman i+1. So a person may have
// two unions, but no two people meet twice (ONT-023).
func marry(random *rand.Rand, members []member) []couple {
	var couples []couple
	for start := 0; start < len(members); start += neighbours {
		var men, women []member
		for _, m := range members[start:min(start+neighbours, len(members))] {
			if m.sex == Male {
				men = append(men, m)
			} else {
				women = append(women, m)
			}
		}
		random.Shuffle(len(men), func(i, j int) { men[i], men[j] = men[j], men[i] })
		for i, man := range men {
			if i < len(women) && random.IntN(10) != 0 && !siblings(man, women[i]) {
				couples = append(couples, couple{man, women[i]})
			}
			if i+1 < len(women) && random.IntN(10) == 0 && !siblings(man, women[i+1]) {
				couples = append(couples, couple{man, women[i+1]})
			}
		}
	}
	return couples
}

// siblings is also true for half-siblings.
func siblings(a, b member) bool {
	return a.father != 0 && a.father == b.father || a.mother != 0 && a.mother == b.mother
}

func pick(random *rand.Rand, words []word) word { return words[random.IntN(len(words))] }
