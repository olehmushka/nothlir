package genealogy

import (
	"context"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// PersonAround is a person as the list shows them, together with their sex.
type PersonAround struct {
	ListedPerson
	// Sex is nil when it is unknown.
	Sex *Sex
}

// Surroundings are the people near one person, and all links between them.
type Surroundings struct {
	// People has each person once. The one who was asked about is the first, and nearer people come before others.
	People []PersonAround
	// Parentages and Unions have only links with both people in People. Links near the first person come before others.
	Parentages []Parentage
	Unions     []Union
}

// Around returns everyone who is at most this many links away from the person. A link goes to a parent, a child or a
// partner. Around returns ErrNotFound if the person is not in the tree, and also if the user may not read the tree.
func (s *Service) Around(ctx context.Context, user, tree, person shared.ID, limit int) (Surroundings, error) {
	languages, err := s.access.Languages(ctx, user, tree)
	if err != nil {
		return Surroundings{}, err
	}
	around := Surroundings{}
	ids, isShown, isRead := []shared.ID{person}, map[shared.ID]bool{person: true}, map[shared.ID]bool{}
	// add says if the link belongs to the answer. Within the limit, it also adds the person at the other end.
	add := func(link, one, other shared.ID, withinLimit bool) bool {
		if isRead[link] || !withinLimit && !(isShown[one] && isShown[other]) {
			return false
		}
		isRead[link] = true
		for _, id := range []shared.ID{one, other} {
			if !isShown[id] {
				isShown[id] = true
				ids = append(ids, id)
			}
		}
		return true
	}
	// Each step asks once about all people that the step before found. The last step finds nobody new, only the links
	// between the people at the edge.
	for step, asked := 0, 0; asked < len(ids); step++ {
		parentages, unions, err := s.store.LinksOf(ctx, tree, ids[asked:])
		if err != nil {
			return Surroundings{}, err
		}
		asked = len(ids)
		for _, link := range parentages {
			if add(link.ID, link.Child, link.Parent, step < limit) {
				around.Parentages = append(around.Parentages, link)
			}
		}
		for _, union := range unions {
			if add(union.ID, union.Partners[0], union.Partners[1], step < limit) {
				around.Unions = append(around.Unions, union)
			}
		}
	}
	people, err := s.store.People(ctx, tree, ids)
	if err != nil {
		return Surroundings{}, err
	}
	found := make(map[shared.ID]Person, len(people))
	for _, person := range people {
		found[person.ID] = person
	}
	if _, ok := found[person]; !ok {
		return Surroundings{}, ErrNotFound
	}
	// Someone was deleted after their links were read, so these links are old.
	if len(found) < len(ids) {
		return s.Around(ctx, user, tree, person, limit)
	}
	for _, id := range ids {
		person := found[id]
		var mainName *Name
		if name, ok := person.MainName(); ok {
			mainName = &name
		}
		around.People = append(around.People, PersonAround{ListedPerson: languages.listed(id, mainName), Sex: person.Sex})
	}
	return around, nil
}
