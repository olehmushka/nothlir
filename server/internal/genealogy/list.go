package genealogy

import (
	"context"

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

// List returns the people who come after the place, or the first ones without a place. It returns ErrNotFound if the user
// may not read the tree.
func (s *Service) List(ctx context.Context, user, tree shared.ID, after *Place) (ListPart, error) {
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
		entries, err = s.store.ListPart(ctx, tree, after, ListPartSize+1)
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
		part.People = append(part.People, entry.shownIn(languages))
	}
	return part, nil
}

func (e ListEntry) shownIn(languages Languages) ListedPerson {
	person := ListedPerson{ID: e.Place.Person}
	if e.MainName == nil {
		return person
	}
	name := e.MainName.In(languages.Main)
	person.Name = &name
	if languages.Second != nil {
		if second := e.MainName.In(*languages.Second); second != name {
			person.SecondName = &second
		}
	}
	return person
}
