package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/raitucarp/gomix/cmd/gomix/internal/shortcuts"
)

func runShortcuts(args []string) {
	flags := flag.NewFlagSet("shortcuts", flag.ExitOnError)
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
	output := flags.String("o", "zz_shortcuts.go", "output file name")
	dry := flags.Bool("n", false, "print the file instead of writing it")
	flags.Parse(args)

	name, found, err := shortcuts.Find(".", *output)
	if err == nil {
		var source []byte
		source, err = shortcuts.Render(name, found)
		if err == nil && *dry {
			os.Stdout.Write(source)
			return
		}
		if err == nil {
			err = os.WriteFile(*output, source, 0o644)
		}
		if err == nil {
			fmt.Fprintf(os.Stderr, "wrote %s: %d shortcuts\n", *output, len(found))
		}
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gomix shortcuts:", err)
		os.Exit(1)
	}
}
