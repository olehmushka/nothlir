package genealogy

import (
	"context"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// SeenClaims are the names and the sex that the user saw before they removed all of them.
type SeenClaims struct {
	// Names has the version of each name.
	Names map[shared.ID]int64
	// Sex is nil when the user saw no sex.
	Sex *SeenSex
}

// are says if these are exactly the names and the sex of the person, in the same versions.
func (c SeenClaims) are(person Person) bool {
	for _, name := range person.Names {
		if version, ok := c.Names[name.ID]; !ok || version != name.Version {
			return false
		}
	}
	return len(c.Names) == len(person.Names) && person.Sex.is(c.Sex)
}

// RemoveNamesAndSex deletes all names and clears the sex, and returns the changed person. The person and all their links stay,
// so nobody loses a path (GEN-025). Each removed value has its own record, as if the user had removed them one by one. If the
// person has other names or another sex than the user saw, nothing is saved, and RemoveNamesAndSex returns the current
// person with ErrChanged.
func (s *Service) RemoveNamesAndSex(ctx context.Context, user, tree, id shared.ID, seen SeenClaims) (Person, error) {
	// An unknown sex breaks no rule, so the links need no lock.
	return s.changeAll(ctx, user, tree, id, noLock, func(ctx context.Context, person *Person) ([]Change, error) {
		if !seen.are(*person) {
			return nil, ErrChanged
		}
		var changes []Change
		for _, name := range person.Names {
			change, err := s.deleteName(ctx, person, name)
			if err != nil {
				return nil, err
			}
			changes = append(changes, *change)
		}
		if sex := person.Sex; sex != nil {
			person.Sex = nil
			if err := s.store.SaveSex(ctx, *person); err != nil {
				return nil, err
			}
			changes = append(changes, Change{Command: commandClearSex, Subject: sex.ID, SexBefore: sex})
		}
		return changes, nil
	})
}
