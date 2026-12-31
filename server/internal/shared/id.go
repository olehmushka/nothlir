// Package shared holds the small types that all contexts use.
package shared

import "github.com/google/uuid"

// ID says which thing is meant. It never changes, and it gives no access (D0008).
type ID uuid.UUID

// NewID makes an ID that is unique everywhere, without asking the database.
func NewID() ID {
	// The only possible error is a computer without random numbers. Go stops the program before that.
	return ID(uuid.Must(uuid.NewV7()))
}

// String returns lowercase text with hyphens.
func (id ID) String() string {
	return uuid.UUID(id).String()
}
