package cliargs

import (
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// ErrUsage marks invalid command-line arguments.
var ErrUsage = errors.New("usage: args <name> [repeat]")

// Options contains validated user arguments.
type Options struct {
	Name   string
	Repeat int
}

// Parse validates the arguments passed after os.Args[0].
func Parse(args []string) (Options, error) {
	if len(args) < 1 || len(args) > 2 {
		return Options{}, ErrUsage
	}

	name := strings.TrimSpace(args[0])
	if name == "" {
		return Options{}, ErrUsage
	}

	repeat := 1
	if len(args) == 2 {
		value, err := strconv.Atoi(args[1])
		if err != nil || value <= 0 {
			return Options{}, fmt.Errorf("%w: repeat must be a positive integer", ErrUsage)
		}
		repeat = value
	}

	return Options{Name: name, Repeat: repeat}, nil
}

// Run contains the testable command behavior; main only supplies dependencies.
func Run(args []string, out io.Writer) error {
	options, err := Parse(args)
	if err != nil {
		return err
	}

	for range options.Repeat {
		if _, err := fmt.Fprintf(out, "hello, %s\n", options.Name); err != nil {
			return err
		}
	}
	return nil
}

// Example returns deterministic output used by the classroom demo.
func Example() string {
	var out strings.Builder
	_ = Run([]string{"Maria", "2"}, &out)
	return out.String()
}
