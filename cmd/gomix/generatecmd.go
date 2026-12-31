package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/raitucarp/gomix/cmd/gomix/internal/generate"
)

func runGenerate(args []string) {
	flags := flag.NewFlagSet("generate", flag.ExitOnError)
	flags.Usage = func() {
		fmt.Fprint(flags.Output(), `Usage: gomix generate [flags] [packages]

Runs go generate in every package that the patterns match (default: the
current package), several at once. A package starts after the packages of
the list that it imports, so its generators see their output; when one
fails, the packages importing it are skipped and the others carry on.

A package whose directives are all gomix alias and gomix shortcuts has them
run in this process, with this gomix, instead of through go generate and
go run: the same files, without starting several programs per package.

	gomix generate ./...

Flags:
`)
		flags.PrintDefaults()
	}
	parallel := flags.Int("p", runtime.NumCPU(), "how many packages to generate at once")
	run := flags.String("run", "", "run only the directives matching this regular expression (go generate -run)")
	skip := flags.String("skip", "", "skip the directives matching this regular expression (go generate -skip)")
	flags.Parse(args)

	patterns := flags.Args()
	if len(patterns) == 0 {
		patterns = []string{"."}
	}
	var goFlags []string
	if *run != "" {
		goFlags = append(goFlags, "-run", *run)
	}
	if *skip != "" {
		goFlags = append(goFlags, "-skip", *skip)
	}

	started := time.Now()
	packages, err := generate.List(".", patterns)
	if err == nil {
		err = generate.Run(packages, generate.Options{Parallel: *parallel, Output: os.Stderr, Run: generatePackage(goFlags)})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gomix generate:", err)
		os.Exit(1)
	}
	noun := "packages"
	if len(packages) == 1 {
		noun = "package"
	}
	fmt.Fprintf(os.Stderr, "generated %d %s in %s\n", len(packages), noun, time.Since(started).Round(100*time.Millisecond))
}

// inProcess lists the gomix commands that generatePackage runs itself.
var inProcess = map[string]func(dir string, args []string, stdout, stderr io.Writer) error{
	"alias":     aliasCommand,
	"shortcuts": shortcutsCommand,
	"messages":  messagesCommand,
}

// generatePackage returns the Runner for gomix generate. A package whose
// directives are all gomix alias, shortcuts and messages runs them in this
// process, which saves starting go generate, go run and the tool for each:
// most of the time a component package takes. Any other package, or any
// package when go generate flags are given, goes to go generate.
func generatePackage(goFlags []string) generate.Runner {
	fallback := generate.GoGenerate(goFlags)
	return func(pkg *generate.Package) ([]byte, error) {
		if len(goFlags) > 0 {
			return fallback(pkg)
		}
		directives, ownOnly, err := generate.GomixOnly(pkg, slices.Collect(maps.Keys(inProcess))...)
		if err != nil || !ownOnly {
			return fallback(pkg)
		}
		var output bytes.Buffer
		for _, directive := range directives {
			command, arguments, _ := directive.Gomix()
			if err := inProcess[command](pkg.Dir, arguments, &output, &output); err != nil {
				if !errors.As(err, new(usageError)) {
					fmt.Fprintf(&output, "gomix %s: %v\n", command, err)
				}
				return output.Bytes(), fmt.Errorf("%s: gomix %s failed", directive.File, strings.Join(directive.Words[3:], " "))
			}
		}
		return output.Bytes(), nil
	}
}
