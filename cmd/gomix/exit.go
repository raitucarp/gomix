package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
)

// usageError is a flag error; the flag package has already printed it with
// the command's usage.
type usageError struct{ error }

func (e usageError) Unwrap() error { return e.error }

// exit ends the program after a command: status 0 when it succeeded or
// printed its help, 2 for a flag error and 1 for any other error, which it
// prints as "gomix <command>: <error>".
func exit(command string, err error) {
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		os.Exit(0)
	case errors.As(err, new(usageError)):
		os.Exit(2)
	default:
		fmt.Fprintf(os.Stderr, "gomix %s: %v\n", command, err)
		os.Exit(1)
	}
}
