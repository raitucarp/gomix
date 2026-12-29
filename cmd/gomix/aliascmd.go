package main

import (
	"flag"
	"fmt"
	"github.com/raitucarp/gomix/cmd/gomix/internal/alias"
	"os"
	"os/exec"
	"strings"
)

func runAlias(args []string) {
	fs := flag.NewFlagSet("alias", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), `Usage: gomix alias [flags]

Generates a file that aliases the gomix API into the package in the current
directory, so you can write App(...), PageAt(...), VStack(...) without
package qualifiers. Keep the command next to your code so go generate
refreshes the file after upgrading gomix:

	//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias

By default it covers:
%s
When two packages export the same name, the earlier package in that list
keeps it and the other is prefixed (element.Text becomes HtmlText,
styles.Grid becomes CssGrid). Names your package already declares are left
to your declarations.

Flags:
`, "\t"+strings.Join(alias.DefaultScope, "\n\t")+"\n")
		fs.PrintDefaults()
	}

	out := fs.String("o", "alias.go", "output file name")
	pkg := fs.String("pkg", "", "package name (default: detected, or main)")
	scope := fs.String("scope", "", "packages to alias instead of the default list, comma-separated (same syntax as -include)")
	include := fs.String("include", "", "extra packages, comma-separated (e.g. addons/htmx,theme/presets/openprops)")
	exclude := fs.String("exclude", "", "packages to leave out, comma-separated (\"/...\" matches sub-packages)")
	dry := fs.Bool("n", false, "print the file instead of writing it")
	tidy := fs.Bool("tidy", true, "run go mod tidy after writing, so new imports are in go.sum")
	fs.Parse(args)

	opts := alias.Options{
		Dir:     ".",
		Output:  *out,
		Package: *pkg,
		Scope:   expandScope(split(*scope)),
		Include: split(*include),
		Exclude: split(*exclude),
	}

	if *dry {
		res, err := alias.Generate(opts)
		if err != nil {
			fmt.Fprintln(os.Stderr, "gomix alias:", err)
			os.Exit(1)
		}
		os.Stdout.Write(res.Source)
		return
	}

	if _, err := alias.Write(opts, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "gomix alias:", err)
		os.Exit(1)
	}

	if *tidy {
		cmd := exec.Command("go", "mod", "tidy")
		cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
		if err := cmd.Run(); err != nil {
			fmt.Fprintln(os.Stderr, "gomix alias: go mod tidy:", err)
			os.Exit(1)
		}
	}
}

func split(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.Split(s, ",")
}

// expandScope makes -scope patterns absolute like -include patterns.
func expandScope(patterns []string) []string {
	if len(patterns) == 0 {
		return nil
	}
	return alias.ExpandPatterns(patterns)
}
