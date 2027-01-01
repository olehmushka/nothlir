// Command measure loads an invented tree into PostgreSQL, and prints how long the reads take. It fails if one is too slow.
// It works in its own database, and deletes it at the end.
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
	// Ctrl+C cancels the context, so the database is still deleted.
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

	err := measurePeople(ctx, databaseURL, *people, limit, out)
	if errors.Is(err, measure.ErrAddress) {
		return fmt.Errorf("%s: %w", settings.DatabaseURLVariable, err)
	}
	return err
}

// measurePeople reads people, the list and the people around a person, with the code of the application.
func measurePeople(ctx context.Context, databaseURL string, count int, limit time.Duration, out io.Writer) error {
	return measure.InDatabase(ctx, databaseURL, func(ctx context.Context, address string) error {
		start := time.Now()
		people, err := measure.LoadPeople(ctx, address, invent.Tree(count, seed))
		if err != nil {
			return err
		}
		defer people.Close()
		fmt.Fprintf(out, "people:    %d\nload:      %v\n", people.Count, time.Since(start).Round(time.Millisecond))

		start = time.Now()
		if err := people.MakeList(ctx); err != nil {
			return err
		}
		fmt.Fprintf(out, "make list: %v\nreads:     %d of each kind\n\n", time.Since(start).Round(time.Millisecond), reads)

		// All kinds are measured, also after one that is too slow.
		var slow error
		for _, kind := range measure.Kinds {
			times, largest, err := people.TimeReads(ctx, kind, reads, seed)
			if err != nil {
				return errors.Join(slow, err)
			}
			summary := measure.Summarize(times)
			fmt.Fprintf(out, "%-17s middle %v, 95%% %v, slowest %v", string(kind)+":", summary.Middle.Round(time.Microsecond),
				summary.P95.Round(time.Microsecond), summary.Slowest.Round(time.Microsecond))
			if kind.IsAround() {
				fmt.Fprintf(out, ", largest %d people", largest)
			}
			fmt.Fprintln(out)
			if err := summary.Check(limit); err != nil {
				slow = errors.Join(slow, fmt.Errorf("%s: %w", kind, err))
			}
		}
		return slow
	})
}
