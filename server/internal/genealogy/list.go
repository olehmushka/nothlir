package genealogy

import (
	"context"
	"slices"
	"strings"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ListPartSize is how many people are in each part of the list, except the last one.
const ListPartSize = 100

// Languages are the ones in which a tree shows its names (TRE-009).
type Languages struct {
	Main Language
	// Second is nil when the tree has only one.
	Second *Language
}

// Place says where a person stands in the list. People are sorted by surname and then by given name, and those without a
// surname come last. The ID keeps the order of equal names the same (GEN-050).
type Place struct {
	Surname, GivenName string
	Person             shared.ID
}

// PlaceIn returns the place for the main name in this language. A person without a name also has a place.
func (p Person) PlaceIn(language Language) Place {
	place := Place{Person: p.ID}
	if name, ok := p.MainName(); ok {
		parts := name.In(language).Parts
		place.Surname, place.GivenName = parts.Surname, parts.GivenName
	}
	return place
}

// FilteredNames returns what the filter of the list looks at: the given name and the surname in every form of every name
// (GEN-051). They are written as filtered writes them, and each one comes once.
func (p Person) FilteredNames() []string {
	var names []string
	for _, name := range p.Names {
		for _, form := range name.Forms {
			for _, part := range []string{form.Parts.GivenName, form.Parts.Surname} {
				if part = filtered(part); part != "" && !slices.Contains(names, part) {
					names = append(names, part)
				}
			}
		}
	}
	return names
}

// filtered writes a text so that upper case does not matter (GEN-051). One capital letter can have two small ones, such as
// Σ with σ and ς. Going through capital letters makes them equal.
func filtered(text string) string {
	return strings.ToLower(strings.ToUpper(strings.TrimSpace(text)))
}

// ListEntry is what the store knows about a person in the list.
type ListEntry struct {
	// Place can have shorter names than the person, if the store can't sort by very long ones.
	Place Place
	// MainName is nil when the person has no name.
	MainName *Name
}

// ListedPerson is a person as the list shows them.
type ListedPerson struct {
	ID shared.ID
	// Name is the main name in the main language of the tree. It is nil when the person has no name.
	Name *Form
	// SecondName is the same name in the second language. It is nil when there is no such language, or when it would show
	// the same form again.
	SecondName *Form
}

// ListPart is some people who stand one after another in the list.
type ListPart struct {
	People []ListedPerson
	// Next is where the next part starts. It is nil in the last part.
	Next *Place
}

// List returns the people who come after the place, or the first ones without a place. If the start has a text, only people
// with a name that starts with it are in the list (GEN-051). List returns ErrNotFound if the user may not read the tree.
func (s *Service) List(ctx context.Context, user, tree shared.ID, start string, after *Place) (ListPart, error) {
	languages, err := s.access.Languages(ctx, user, tree)
	if err != nil {
		return ListPart{}, err
	}
	var entries []ListEntry
	err = s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		if err := s.store.PrepareList(ctx, tree, languages.Main); err != nil {
			return err
		}
		// One more person says if there is a next part.
		entries, err = s.store.ListPart(ctx, tree, filtered(start), after, ListPartSize+1)
		return err
	})
	if err != nil {
		return ListPart{}, err
	}
	var part ListPart
	if len(entries) > ListPartSize {
		entries = entries[:ListPartSize]
		part.Next = &entries[ListPartSize-1].Place
	}
	for _, entry := range entries {
		part.People = append(part.People, languages.listed(entry.Place.Person, entry.MainName))
	}
	return part, nil
}

// listed returns a person with this main name, which is nil when they have no name.
func (l Languages) listed(id shared.ID, mainName *Name) ListedPerson {
	person := ListedPerson{ID: id}
	if mainName == nil {
		return person
	}
	name := mainName.In(l.Main)
	person.Name = &name
	if l.Second != nil {
		if second := mainName.In(*l.Second); second != name {
			person.SecondName = &second
		}
	}
	return person
}

// listedPerson returns the person with their main name.
func (l Languages) listedPerson(person Person) ListedPerson {
	if name, ok := person.MainName(); ok {
		return l.listed(person.ID, &name)
	}
	return l.listed(person.ID, nil)
}
