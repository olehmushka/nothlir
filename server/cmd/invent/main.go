// Command invent prints an invented tree, with one JSON object on each line.
package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/olehmushka/nothlir/server/internal/invent"
)

func main() {
	err := run(os.Args[1:], os.Stdout)
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "invent:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	flags := flag.NewFlagSet("invent", flag.ContinueOnError)
	people := flags.Int("people", 1000, "how many people to invent")
	seed := flags.Uint64("seed", 1, "another seed gives another tree")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return fmt.Errorf("unknown argument %q", flags.Arg(0))
	}
	if *people < 0 {
		return fmt.Errorf("the number of people is %d, but it can't be below 0", *people)
	}

	buffer := bufio.NewWriter(out)
	encoder := json.NewEncoder(buffer)
	for object := range invent.Tree(*people, *seed) {
		if err := encoder.Encode(withType(object)); err != nil {
			return err
		}
	}
	return buffer.Flush()
}

// withType adds the type of the object to its fields.
func withType(object invent.Object) any {
	switch o := object.(type) {
	case invent.Person:
		return struct {
			Type string `json:"type"`
			invent.Person
		}{"person", o}
	case invent.Parentage:
		return struct {
			Type string `json:"type"`
			invent.Parentage
		}{"parentage", o}
	case invent.Union:
		return struct {
			Type string `json:"type"`
			invent.Union
		}{"union", o}
	default:
		panic(fmt.Sprintf("unknown object %T", object))
	}
}
