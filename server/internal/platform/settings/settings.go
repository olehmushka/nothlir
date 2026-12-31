// Package settings reads what can be changed from outside the program.
package settings

import (
	"cmp"
	"os"
)

// There is no sign-in yet, so by default only this computer can reach the server.
const defaultAddress = "127.0.0.1:8080"

// DatabaseURLVariable is the name of the variable that holds the address of the database.
const DatabaseURLVariable = "NOTHLIR_DATABASE_URL"

// WebDirVariable is the name of the variable that holds the folder of the built web client.
const WebDirVariable = "NOTHLIR_WEB_DIR"

// Settings of the server.
type Settings struct {
	// Address is the network address on which the server listens.
	Address string
	// DatabaseURL is the address of the database, or empty when it is not set. It can hold a password,
	// so never write it to a log.
	DatabaseURL string
	// WebDir is the folder with the built web client. When it is empty, the server gives only the API.
	WebDir string
}

// FromEnvironment reads the settings. An empty variable is the same as a missing one.
func FromEnvironment() Settings {
	return Settings{
		Address:     cmp.Or(os.Getenv("NOTHLIR_ADDRESS"), defaultAddress),
		DatabaseURL: os.Getenv(DatabaseURLVariable),
		WebDir:      os.Getenv(WebDirVariable),
	}
}
