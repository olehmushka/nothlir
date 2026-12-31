// Package postgres connects the server to PostgreSQL and applies the migrations.
package postgres

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// connectTimeout is how long the database may take to answer when the server starts.
const connectTimeout = 10 * time.Second

// A server asks for the lock every second, and gives up after lockAttempts.
const (
	lockIntervalSeconds = 1
	lockAttempts        = 300
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

// Database is a pool of connections to one database.
type Database struct {
	pool *pgxpool.Pool
}

// New reads the address of the database. It does not connect yet.
func New(databaseURL string) (*Database, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		// The cause can repeat a part of the address, and so a part of the password.
		return nil, errors.New("the address of the database is not valid")
	}
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("cannot prepare the database connections: %w", err)
	}
	return &Database{pool: pool}, nil
}

// Start connects to the database and applies the new migrations.
func (d *Database) Start(ctx context.Context) error {
	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := d.Ping(pingCtx); err != nil {
		return fmt.Errorf("cannot connect to the database: %w", err)
	}
	if err := d.migrate(ctx); err != nil {
		return fmt.Errorf("cannot apply the migrations: %w", err)
	}
	return nil
}

// Ping returns an error if the database does not answer.
func (d *Database) Ping(ctx context.Context) error {
	return d.pool.Ping(ctx)
}

// Pool gives the connections to the adapters of the contexts.
func (d *Database) Pool() *pgxpool.Pool {
	return d.pool
}

// Close waits until all connections are free, and closes them.
func (d *Database) Close() {
	d.pool.Close()
}

func (d *Database) migrate(ctx context.Context) error {
	files, err := fs.Sub(migrationFiles, "migrations")
	if err != nil {
		return err
	}
	// Two servers may start at the same time. Without the lock, both would apply the same migration.
	locker, err := lock.NewPostgresSessionLocker(lock.WithLockTimeout(lockIntervalSeconds, lockAttempts))
	if err != nil {
		return err
	}
	db := stdlib.OpenDBFromPool(d.pool)
	defer db.Close()
	provider, err := goose.NewProvider(goose.DialectPostgres, db, files, goose.WithSessionLocker(locker))
	if err != nil {
		return err
	}
	applied, err := provider.Up(ctx)
	if err != nil {
		return err
	}
	for _, migration := range applied {
		slog.Info("migration applied", "file", migration.Source.Path)
	}
	return nil
}
