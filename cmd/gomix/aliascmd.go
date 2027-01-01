package main

import (
	"flag"
	"fmt"
	"github.com/raitucarp/gomix/cmd/gomix/internal/alias"
	"io"
	"os"
	"os/exec"
	"strings"
)

func runAlias(args []string) {
	exit("alias", aliasCommand(".", args, os.Stdout, os.Stderr))
}

// aliasCommand runs gomix alias in dir: it writes the file there, prints a
// requested file to stdout and reports to stderr.
func aliasCommand(dir string, args []string, stdout, stderr io.Writer) error {
	fs := flag.NewFlagSet("alias", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), `Usage: gomix alias [flags]

Generates a file that aliases the gomix API into the package in the current
directory, so you can write App(...), PageAt(...), VStack(...) without
package qualifiers. The file holds only the names your package uses: write
a new one, run go generate, and it is added. Keep the command next to your
code so go generate refreshes the file as your code and gomix change:

	//go:generate go run github.com/raitucarp/gomix/cmd/gomix alias

By default it covers:
%s
When two packages export the same name, the earlier package in that list
keeps it and the other is prefixed (element.Text becomes HtmlText,
styles.Grid becomes CssGrid). Names your package already declares stay
yours, and the gomix name is prefixed the same way.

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
	all := fs.Bool("all", false, "alias every name of the scope, not only the names the package uses")
	tidy := fs.Bool("tidy", true, "run go mod tidy after writing, so new imports are in go.sum")
	if err := fs.Parse(args); err != nil {
		return usageError{err}
	}

	opts := alias.Options{
		Dir:     dir,
		Output:  *out,
		Package: *pkg,
		Scope:   expandScope(split(*scope)),
		Include: split(*include),
		Exclude: split(*exclude),
		All:     *all,
	}

	if *dry {
		res, err := alias.Generate(opts)
		if err != nil {
			return err
		}
		_, err = stdout.Write(res.Source)
		return err
	}

	if _, err := alias.Write(opts, stderr); err != nil {
		return err
	}

	if *tidy {
		cmd := exec.Command("go", "mod", "tidy")
		cmd.Dir = dir
		cmd.Stdout, cmd.Stderr = stderr, stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("go mod tidy: %w", err)
		}
	}
	return nil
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
