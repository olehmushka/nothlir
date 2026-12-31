// Package settings reads what can be changed from outside the program.
package settings

import (
	"cmp"
	"os"
)

// There is no sign-in yet, so by default only this computer can reach the server.
const defaultAddress = "127.0.0.1:8080"

// Settings of the server.
type Settings struct {
	// Address is the network address on which the server listens.
	Address string
}

// FromEnvironment reads the settings. An empty variable means the default.
func FromEnvironment() Settings {
	return Settings{Address: cmp.Or(os.Getenv("NOTHLIR_ADDRESS"), defaultAddress)}
}
