// Command gomix is the gomix command-line tool.
//
// Usage:
//
//	gomix alias [flags]       generate alias.go for the current package
//	gomix shortcuts [flags]   generate a method per value of every option
//	gomix messages [flags]    generate a method per message of a catalog
//	gomix generate [packages] run go generate in many packages at once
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

	alias       generate alias.go, re-exporting the gomix API into your package
	shortcuts   generate one method per value of every option of a component
	messages    generate one method per message of the package's translations
	generate    run go generate in many packages at once, in dependency order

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
	case "shortcuts":
		runShortcuts(os.Args[2:])
	case "messages":
		runMessages(os.Args[2:])
	case "generate":
		runGenerate(os.Args[2:])
	case "-h", "-help", "--help", "help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "gomix: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
}
