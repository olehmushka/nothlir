// Command measure loads an invented tree into PostgreSQL, reads four generations around random people, and prints the times.
// It fails if a read is too slow. It works in its own schema, and deletes it at the end.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/olehmushka/nothlir/server/internal/invent"
	"github.com/olehmushka/nothlir/server/internal/measure"
	"github.com/olehmushka/nothlir/server/internal/platform/settings"
)

// limit is from MAP-007.
const limit = time.Second

const (
	reads = 200
	// The seed is always the same, so two runs measure the same tree and the same people.
	seed = 1
)

func main() {
	// Ctrl+C cancels the context, so the schema is still deleted.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Args[1:], settings.FromEnvironment().DatabaseURL, limit, os.Stdout)
	stop()
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "measure:", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, args []string, databaseURL string, limit time.Duration, out io.Writer) error {
	flags := flag.NewFlagSet("measure", flag.ContinueOnError)
	people := flags.Int("people", 1_000_000, "how many people to load")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unknown argument %q", flags.Arg(0))
	}
	if *people < 1 {
		return fmt.Errorf("the number of people is %d, but it can't be below 1", *people)
	}
	if databaseURL == "" {
		return fmt.Errorf("%s is not set", settings.DatabaseURLVariable)
	}

	err := measure.InSchema(ctx, databaseURL, func(ctx context.Context, connection *pgx.Conn) error {
		start := time.Now()
		loaded, err := measure.Load(ctx, connection, invent.Tree(*people, seed))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "people:  %d\nload:    %v\n", loaded, time.Since(start).Round(time.Millisecond))

		times, err := measure.TimeReads(ctx, connection, loaded, reads, seed)
		if err != nil {
			return err
		}
		summary := measure.Summarize(times)
		fmt.Fprintf(out, "reads:   %d\nmiddle:  %v\n95%%:     %v\nslowest: %v\n", len(times),
			summary.Middle.Round(time.Microsecond), summary.P95.Round(time.Microsecond), summary.Slowest.Round(time.Microsecond))
		return summary.Check(limit)
	})
	if errors.Is(err, measure.ErrAddress) {
		return fmt.Errorf("%s: %w", settings.DatabaseURLVariable, err)
	}
	return err
}
