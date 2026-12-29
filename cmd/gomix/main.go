// Command gomix is the gomix command-line tool.
//
// Usage:
//
//	gomix alias [flags]   generate alias.go for the current package
//
// Run it without installing:
//
//	go run github.com/raitucarp/gomix/cmd/gomix alias
package main

import (
	"fmt"
	"os"
)

const usage = `gomix is the gomix command-line tool.

Usage:

	gomix <command> [flags]

Commands:

	alias   generate alias.go, re-exporting the gomix API into your package

Run "gomix <command> -h" for a command's flags.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "alias":
		runAlias(os.Args[2:])
	case "-h", "-help", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "gomix: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
