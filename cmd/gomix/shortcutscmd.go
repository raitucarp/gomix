package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/raitucarp/gomix/cmd/gomix/internal/shortcuts"
)

func runShortcuts(args []string) {
	exit("shortcuts", shortcutsCommand(".", args, os.Stdout, os.Stderr))
}

// shortcutsCommand runs gomix shortcuts in dir: it writes the file there,
// prints a requested file to stdout and reports to stderr.
func shortcutsCommand(dir string, args []string, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("shortcuts", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), `Usage: gomix shortcuts [flags]

Generates one method per value of every option of the components in the
current package. An option is a method taking one value of a named type and
returning its receiver, such as Variant(Variant) or Size(ComponentSize); for
each exported constant of that type it writes a method calling the option
with that value: VariantEnclosed(), SizeMd(), SizeMedium(). Methods the
package declares itself are left alone. Keep the command next to the code:

	//go:generate go run github.com/raitucarp/gomix/cmd/gomix shortcuts

Flags:
`)
		flags.PrintDefaults()
	}
	output := flags.String("o", "shortcuts.go", "output file name")
	dry := flags.Bool("n", false, "print the file instead of writing it")
	if err := flags.Parse(args); err != nil {
		return usageError{err}
	}

	name, found, err := shortcuts.Find(dir, *output)
	if err != nil {
		return err
	}
	source, err := shortcuts.Render(name, found)
	if err != nil {
		return err
	}
	if *dry {
		_, err = stdout.Write(source)
		return err
	}
	path := filepath.Join(dir, *output)
	if err := os.WriteFile(path, source, 0o644); err != nil {
		return err
	}
	// The path never comes right before a colon: CI problem matchers read
	// "file.go: message" as an error in that file.
	fmt.Fprintf(stderr, "wrote %d shortcuts to %s\n", len(found), path)
	return nil
}
