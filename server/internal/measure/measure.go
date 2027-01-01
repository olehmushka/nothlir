// Package measure finds out how fast the server reads a large tree. It uses the real tables and the real services.
package measure

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"iter"
	mathrand "math/rand/v2"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/invent"
)

// dropTimeout is long enough to delete a million people, but the command does not wait forever for a lock.
const dropTimeout = time.Minute

// ErrTooSlow means that a read did not stay under the limit.
var ErrTooSlow = errors.New("the slowest read is too slow")

// ErrAddress means that the address of the database is not valid.
var ErrAddress = errors.New("the address of the database is not valid")

// copyRows fills one table from the objects of type T. The function rows gives the rows of one object, and returns false
// when yield does.
func copyRows[T invent.Object](ctx context.Context, connection *pgx.Conn, table string, columns []string,
	objects iter.Seq[invent.Object], rows func(object T, yield func(...any) bool) bool,
) (int, error) {
	next, stop := iter.Pull(func(yield func([]any) bool) {
		for object := range objects {
			if o, ok := object.(T); ok && !rows(o, func(values ...any) bool { return yield(values) }) {
				return
			}
		}
	})
	defer stop()
	count, err := connection.CopyFrom(ctx, pgx.Identifier{table}, columns, pgx.CopyFromFunc(func() ([]any, error) {
		// After the last row, next returns nil, and nil ends the copy.
		row, _ := next()
		return row, nil
	}))
	if err != nil {
		return 0, fmt.Errorf("cannot load the table %s: %w", table, err)
	}
	return int(count), nil
}

// Summary describes many times with three of them.
type Summary struct {
	// Half of the times are not above Middle, and 95% are not above P95.
	Middle, P95, Slowest time.Duration
}

// Summarize needs at least one time.
func Summarize(times []time.Duration) Summary {
	sorted := slices.Sorted(slices.Values(times))
	at := func(percent int) time.Duration { return sorted[(len(sorted)*percent+99)/100-1] }
	return Summary{Middle: at(50), P95: at(95), Slowest: at(100)}
}

// Check returns ErrTooSlow if the slowest time is not under the limit.
func (s Summary) Check(limit time.Duration) error {
	if s.Slowest >= limit {
		return fmt.Errorf("%w: it took %v, and the limit is %v", ErrTooSlow, s.Slowest, limit)
	}
	return nil
}

// UUID turns the number of an invented person into a UUIDv7, in the same way each time. The time in it grows by one
// millisecond with each number, as if the people were added one after another.
func UUID(number int) [16]byte {
	const start = 1_767_225_600_000 // The first millisecond of 2026.
	random := mathrand.New(mathrand.NewPCG(uint64(number), 0))
	var id [16]byte
	// The first 6 bytes are the time. The next 2 are random, and so are the last 8.
	binary.BigEndian.PutUint64(id[:8], uint64(start+number)<<16|random.Uint64()&0xffff)
	binary.BigEndian.PutUint64(id[8:], random.Uint64())
	id[6] = id[6]&0x0f | 0x70 // Version 7.
	id[8] = id[8]&0x3f | 0x80 // The variant that RFC 9562 defines.
	return id
}
