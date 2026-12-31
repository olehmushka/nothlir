package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/olehmushka/nothlir/server/internal/shared"
)

// ErrNoTransaction means that a change and its record could be saved one without the other.
var ErrNoTransaction = errors.New("a change must be recorded in the transaction that makes it")

// Change is one row in the table of changes (MAP-006). The database adds the time.
type Change struct {
	Tree    shared.ID
	User    shared.ID
	Command string
	// Subject is the thing that changed.
	Subject shared.ID
	// Before is saved as JSON. It is nil when the command created the subject.
	Before any
}

// Record saves the change. It must run inside InTransaction, together with the change itself.
func (d *Database) Record(ctx context.Context, change Change) error {
	transaction, ok := transactionOf(ctx)
	if !ok {
		return ErrNoTransaction
	}
	_, err := transaction.Exec(ctx,
		"INSERT INTO nothlir.changes (tree, id, changed_by, command, subject, before) VALUES ($1, $2, $3, $4, $5, $6)",
		change.Tree, shared.NewID(), change.User, change.Command, change.Subject, change.Before)
	if err != nil {
		return fmt.Errorf("cannot record the change: %w", err)
	}
	return nil
}
