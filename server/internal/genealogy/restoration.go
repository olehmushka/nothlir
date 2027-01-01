package genealogy

import (
	"context"
	"slices"
	"time"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// DeletedPlace says where a person stands in the list of deleted people. The newest deletion comes first. The ID keeps the
// order of equal times the same.
type DeletedPlace struct {
	DeletedAt time.Time
	Person    shared.ID
}

// DeletedEntry is what the store knows about a deleted person in the list.
type DeletedEntry struct {
	Place DeletedPlace
	// MainName is nil when the person has no name.
	MainName *Name
}

// DeletedPerson is a deleted person as the list shows them.
type DeletedPerson struct {
	ListedPerson
	DeletedAt time.Time
}

// DeletedPart is some people who stand one after another in the list of deleted people.
type DeletedPart struct {
	People []DeletedPerson
	// Next is where the next part starts. It is nil in the last part.
	Next *DeletedPlace
}

// Deleted returns the deleted people who come after the place, or the first ones without a place (GEN-026). It returns
// ErrNotFound if the user may not read the tree.
func (s *Service) Deleted(ctx context.Context, user, tree shared.ID, after *DeletedPlace) (DeletedPart, error) {
	languages, err := s.access.Languages(ctx, user, tree)
	if err != nil {
		return DeletedPart{}, err
	}
	// One more person says if there is a next part.
	entries, err := s.store.DeletedPart(ctx, tree, after, ListPartSize+1)
	if err != nil {
		return DeletedPart{}, err
	}
	var part DeletedPart
	if len(entries) > ListPartSize {
		entries = entries[:ListPartSize]
		part.Next = &entries[ListPartSize-1].Place
	}
	for _, entry := range entries {
		part.People = append(part.People, DeletedPerson{languages.listed(entry.Place.Person, entry.MainName), entry.Place.DeletedAt})
	}
	return part, nil
}

// LostLink is a link that did not come back with a restored person.
type LostLink struct {
	Parentage
	// Other is the person at the other end of the link.
	Other ListedPerson
	// Reason is the rule that the link would break, such as ErrOwnAncestor.
	Reason error
}

// Restored is a person who is back in the tree.
type Restored struct {
	Person Person
	Lost   []LostLink
}

// Restore brings back a deleted person with their links (GEN-026). A link to someone who is still deleted stays hidden until
// that person is restored too. A link that would now break a rule is deleted for good, and is in the answer. No new union is
// made. Restore returns ErrNotFound if the person is not deleted in this tree, or if the user may not change it.
func (s *Service) Restore(ctx context.Context, user, tree, id shared.ID) (Restored, error) {
	if err := found(s.access.MayChange(ctx, user, tree)); err != nil {
		return Restored{}, err
	}
	languages, err := s.access.Languages(ctx, user, tree)
	if err != nil {
		return Restored{}, err
	}
	var restored Restored
	err = s.transactions.InTransaction(ctx, func(ctx context.Context) error {
		// The order of the locks is the same as in AddParentage.
		if err := s.store.LockLinks(ctx, tree); err != nil {
			return err
		}
		deletedAt, err := s.store.RestorePerson(ctx, tree, id)
		if err != nil {
			return err
		}
		if restored.Person, err = s.store.Person(ctx, tree, id); err != nil {
			return err
		}
		// In an empty tree, they become the first person. Otherwise the tree opens around the same person as before.
		if err := s.store.StartWith(ctx, tree, id); err != nil {
			return err
		}
		if err := s.store.SaveInList(ctx, restored.Person); err != nil {
			return err
		}
		err = s.changes.Record(ctx, Change{Tree: tree, User: user, Command: commandRestorePerson, Subject: id, Person: id, DeletedBefore: &deletedAt})
		if err != nil {
			return err
		}
		restored.Lost, err = s.loseBrokenLinks(ctx, user, tree, id, languages)
		return err
	})
	if err != nil {
		return Restored{}, err
	}
	return restored, nil
}

// loseBrokenLinks deletes those links of a restored person that now break a rule. Two links can each be allowed alone, and
// break a rule together. So it checks them one by one, in the order in which they were added, and ignores the later ones.
// It does not check unions, because no rule about them can break while a partner is deleted.
func (s *Service) loseBrokenLinks(ctx context.Context, user, tree, person shared.ID, languages Languages) ([]LostLink, error) {
	links, _, err := s.store.LinksOf(ctx, tree, []shared.ID{person})
	if err != nil {
		return nil, err
	}
	later := make([]shared.ID, len(links))
	for i, link := range links {
		later[i] = link.ID
	}
	var lost []LostLink
	for _, link := range links {
		later = later[1:]
		all, err := s.store.Parents(ctx, tree, link.Child)
		if err != nil {
			return nil, err
		}
		index := slices.IndexFunc(all, func(parent Parent) bool { return parent.ID == link.ID })
		if index < 0 {
			return nil, ErrNotFound
		}
		reason := s.checkParent(ctx, tree, all[index], all, later)
		if reason == nil {
			continue
		}
		if !breaksRule(reason) {
			return nil, reason
		}
		if err := s.store.DeleteParentage(ctx, tree, link.ID); err != nil {
			return nil, err
		}
		err = s.changes.Record(ctx, Change{
			Tree: tree, User: user, Command: commandDeleteParentage, Subject: link.ID, Person: link.Child, ParentageBefore: &link,
		})
		if err != nil {
			return nil, err
		}
		otherID := link.Parent
		if otherID == person {
			otherID = link.Child
		}
		other, err := s.store.Person(ctx, tree, otherID)
		if err != nil {
			return nil, err
		}
		lost = append(lost, LostLink{Parentage: link, Other: languages.listedPerson(other), Reason: reason})
	}
	return lost, nil
}
