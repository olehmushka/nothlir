package postgres

import (
	"context"
	"fmt"

	"github.com/olehmushka/nothlir/server/internal/genealogy"
	"github.com/olehmushka/nothlir/server/internal/shared"
)

// PersonForDeletion locks the list alone, and then the person. Everyone who adds or changes a person, or chooses the first
// one, holds the same lock with SHARE. So nothing about the people of the tree changes until the transaction ends.
func (s *Store) PersonForDeletion(ctx context.Context, tree, id shared.ID) (genealogy.Person, error) {
	return s.lockPerson(ctx, tree, id, "UPDATE")
}

// DeletePerson writes the time of the deletion, and takes the person out of the list and the filter. The names, the sex and
// the links stay in their tables, but the views leave them out (D0012). It must run in a transaction, because it changes
// many rows.
func (s *Store) DeletePerson(ctx context.Context, tree, id shared.ID) error {
	connection := s.database.Connection(ctx)
	// now() is the start of the transaction, and it could have waited for a lock.
	_, err := connection.Exec(ctx, "UPDATE nothlir.people SET deleted_at = clock_timestamp() WHERE tree = $1 AND id = $2", tree, id)
	if err != nil {
		return fmt.Errorf("cannot delete the person: %w", err)
	}
	for _, table := range []string{"people_list_entries", "people_list_names"} {
		if _, err := connection.Exec(ctx, "DELETE FROM nothlir."+table+" WHERE tree = $1 AND person = $2", tree, id); err != nil {
			return fmt.Errorf("cannot take the person out of the list: %w", err)
		}
	}
	return nil
}
