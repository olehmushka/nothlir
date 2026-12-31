// Package postgrestest gives tests an empty database on a real PostgreSQL.
package postgrestest

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
)

const variable = "NOTHLIR_TEST_DATABASE_URL"

// Create makes an empty database, and returns its address. The database is deleted when the test ends.
// Without a test server, the test is skipped on a developer's computer and fails in CI.
func Create(t *testing.T) string {
	t.Helper()
	server := os.Getenv(variable)
	if server == "" {
		if os.Getenv("CI") != "" {
			t.Fatalf("%s is not set, and CI must run the database tests", variable)
		}
		t.Skipf("%s is not set", variable)
	}
	address, err := url.Parse(server)
	if err != nil {
		// The cause repeats the address, which can hold a password.
		t.Fatalf("%s is not a valid URL", variable)
	}
	name := "nothlir_test_" + strings.ToLower(rand.Text())
	execute(t, server, "CREATE DATABASE "+name)
	t.Cleanup(func() { execute(t, server, "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)") })
	address.Path = "/" + name
	return address.String()
}

// Drop deletes a database from Create before the test ends, and closes the connections to it.
func Drop(t *testing.T, databaseURL string) {
	t.Helper()
	address, err := url.Parse(databaseURL)
	if err != nil {
		t.Fatal("the address of the database is not a valid URL")
	}
	name := strings.TrimPrefix(address.Path, "/")
	execute(t, os.Getenv(variable), "DROP DATABASE "+pgx.Identifier{name}.Sanitize()+" WITH (FORCE)")
}

func execute(t *testing.T, server, sql string) {
	t.Helper()
	// The context of the test has already ended when the cleanup runs.
	ctx := context.Background()
	connection, err := pgx.Connect(ctx, server)
	if err != nil {
		t.Fatalf("cannot connect to the test server: %v", err)
	}
	defer connection.Close(ctx)
	if _, err := connection.Exec(ctx, sql); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
}
