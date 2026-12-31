package postgres

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Connection runs SQL. It is a transaction or the pool.
type Connection interface {
	Begin(ctx context.Context) (pgx.Tx, error)
	Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row
}

type transactionKey struct{}

// InTransaction saves everything that the work writes, or nothing if the work returns an error.
//
// A use case opens a transaction through a port of its own context, and passes the context.Context of the work to its
// other ports. The adapters behind them call Connection, which finds the transaction there. So the domain knows only
// that some work belongs together.
func (d *Database) InTransaction(ctx context.Context, work func(ctx context.Context) error) error {
	// Inside another transaction, Begin makes a savepoint. The outer one still decides if anything is saved.
	return pgx.BeginFunc(ctx, d.Connection(ctx), func(transaction pgx.Tx) error {
		return work(context.WithValue(ctx, transactionKey{}, transaction))
	})
}

// Connection gives adapters the transaction of the use case, or the pool when there is none.
// The adapters must not keep it, because the next call can belong to another transaction.
func (d *Database) Connection(ctx context.Context) Connection {
	if transaction, ok := transactionOf(ctx); ok {
		return transaction
	}
	return d.pool
}

func transactionOf(ctx context.Context) (pgx.Tx, bool) {
	transaction, ok := ctx.Value(transactionKey{}).(pgx.Tx)
	return transaction, ok
}
