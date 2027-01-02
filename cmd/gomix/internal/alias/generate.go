// Package alias generates an alias.go file that names the parts of the gomix
// API an application package uses, so its code can write App(...),
// PageAt(...), VStack(...), BgSlate(950) without package qualifiers. The file
// holds only the names the package refers to, unless Options.All asks for
// every name.
package alias

import (
	"fmt"
	"go/token"
	"io"
	"maps"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Module is the gomix module path.
const Module = "github.com/raitucarp/gomix"

// Directive sets the alias prefix of an optional package (an addon, icon
// set or theme preset). Write it in any file of the package:
//
//	//gomix:alias Alpine
//
// Names that don't already contain the prefix get it: alpinejs.Core is
// aliased as AlpineCore, alpinejs.Alpine stays Alpine.
const Directive = "//gomix:alias"

// DefaultScope lists the packages aliased when no scope is given.
var DefaultScope = []string{
	Module,
	Module + "/components/...",
	Module + "/element",
	Module + "/styles",
	Module + "/value",
}

// Options configure a generation run.
type Options struct {
	// Dir is the directory of the target package.
	Dir string
	// Output is the file name written in Dir.
	Output string
	// Package is the target package name; empty means detect from Dir,
	// falling back to "main".
	Package string
	// Scope lists package patterns to alias; empty means DefaultScope.
	Scope []string
	// Include adds package patterns to the scope. Patterns without a dot in
	// their first element are relative to the gomix module ("addons/htmx").
	Include []string
	// Exclude removes package patterns (same syntax as Include, and "/..."
	// suffixes match sub-packages).
	Exclude []string
	// All aliases every name of the scope, not only the names the package
	// uses.
	All bool
}

// Result reports what a run produced.
type Result struct {
	Source    []byte
	Aliases   int
	Renamed   map[string]string // original qualified name -> alias name
	Skipped   []string          // symbols left out, with the reason
	UserNames []string          // symbols renamed because the package declares their name
}

// Generate scans the configured gomix packages from the module in o.Dir and
// returns the alias file source.
func Generate(o Options) (*Result, error) {
	if o.Dir == "" {
		o.Dir = "."
	}
	if o.Output == "" {
		o.Output = "alias.go"
	}

	scope := o.Scope
	if len(scope) == 0 {
		scope = DefaultScope
	}
	scope = append(append([]string{}, scope...), expand(o.Include)...)
	exclude := expand(o.Exclude)

	listed, err := listPackages(o.Dir, scope)
	if err != nil {
		return nil, err
	}

	target, err := filepath.Abs(o.Dir)
	if err != nil {
		return nil, err
	}
	module := listed.module
	if !listed.target {
		if module, err = targetModule(o.Dir); err != nil {
			return nil, err
		}
	}
	var kept []*pkgInfo
	for _, p := range listed.packages {
		p.local = module != "" && module != Module &&
			(p.ImportPath == module || strings.HasPrefix(p.ImportPath, module+"/"))
		if p.Name == "main" || p.Name == "" || len(p.GoFiles) == 0 ||
			sameDir(p.Dir, target) ||
			(strings.Contains(p.ImportPath, "/internal") && !named(p.ImportPath, scope)) ||
			strings.HasSuffix(p.ImportPath, "/tests") ||
			excluded(p.ImportPath, exclude) {
			continue
		}
		kept = append(kept, p)
	}
	sort.Slice(kept, func(i, j int) bool { return kept[i].ImportPath < kept[j].ImportPath })

	userNames, pkgName, err := scanTarget(o.Dir, o.Output)
	if err != nil {
		return nil, err
	}
	if o.Package != "" {
		pkgName = o.Package
	}
	if pkgName == "" {
		pkgName = "main"
	}

	fset := token.NewFileSet()
	var symbols []*symbol
	importPaths := map[string]bool{}
	for _, p := range kept {
		syms, paths, err := scanPackage(fset, p)
		if err != nil {
			return nil, err
		}
		symbols = append(symbols, syms...)
		for path := range paths {
			importPaths[path] = true
		}
	}

	// go list named every dependency; ask again only for an import it did
	// not report, such as one behind a build constraint.
	names := listed.names
	missing := map[string]bool{}
	for path := range importPaths {
		if _, ok := names[path]; !ok {
			missing[path] = true
		}
	}
	more, err := packageNames(o.Dir, missing)
	if err != nil {
		return nil, err
	}
	maps.Copy(names, more)
	for _, p := range kept {
		names[p.ImportPath] = p.Name
	}
	for _, s := range symbols {
		s.imports = resolveImports(s.imports, names)
	}

	res := &Result{Renamed: map[string]string{}}
	symbols = resolveNames(symbols, userNames, res)
	if !o.All {
		// Names are resolved over the whole scope first, so a name's alias
		// never depends on which other names the package happens to use.
		imported := newImportedTypes(listed.everything, names)
		used, err := usedNames(o.Dir, o.Output, pkgName, aliasedTypes(symbols, imported), imported)
		if err != nil {
			return nil, err
		}
		symbols = keepUsed(symbols, used, res)
	}

	src, err := render(pkgName, symbols, names, res)
	if err != nil {
		return nil, err
	}
	res.Source = src
	return res, nil
}

// Write generates the alias file and writes it to o.Dir/o.Output.
func Write(o Options, log io.Writer) (*Result, error) {
	res, err := Generate(o)
	if err != nil {
		return nil, err
	}
	if o.Dir == "" {
		o.Dir = "."
	}
	if o.Output == "" {
		o.Output = "alias.go"
	}
	path := filepath.Join(o.Dir, o.Output)
	if err := os.WriteFile(path, res.Source, 0o644); err != nil {
		return nil, err
	}
	if log != nil {
		// The path never comes right before a colon: CI problem matchers
		// read "file.go: message" as an error in that file.
		fmt.Fprintf(log, "wrote %d aliases to %s", res.Aliases, path)
		if len(res.Renamed) > 0 {
			fmt.Fprintf(log, " (%d renamed to avoid conflicts", len(res.Renamed))
			if len(res.UserNames) > 0 {
				fmt.Fprintf(log, ", %d of them because your package declares the name", len(res.UserNames))
			}
			fmt.Fprint(log, ")")
		}
		fmt.Fprintln(log)
		for _, q := range res.UserNames {
			fmt.Fprintf(log, "  renamed %s to %s: your package declares the same name\n", q, res.Renamed[q])
		}
		for _, s := range res.Skipped {
			fmt.Fprintf(log, "  skipped %s\n", s)
		}
	}
	return res, nil
}

// sameDir reports whether a package lives in the target directory: a
// package never aliases itself.
func sameDir(dir string, target string) bool {
	absolute, err := filepath.Abs(dir)
	return err == nil && strings.EqualFold(filepath.Clean(absolute), filepath.Clean(target))
}

// keepUsed leaves out the symbols whose alias the package never names, and
// their entries in the report.
func keepUsed(symbols []*symbol, used map[string]bool, res *Result) []*symbol {
	var kept []*symbol
	for _, s := range symbols {
		if used[s.alias] {
			kept = append(kept, s)
		} else {
			delete(res.Renamed, qualified(s))
		}
	}
	userNames := res.UserNames[:0]
	for _, name := range res.UserNames {
		if _, ok := res.Renamed[name]; ok {
			userNames = append(userNames, name)
		}
	}
	res.UserNames = userNames
	return kept
}
