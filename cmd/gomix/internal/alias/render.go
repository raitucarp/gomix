package alias

import (
	"bytes"
	"fmt"
	"go/format"
	"go/printer"
	"go/token"
	"path/filepath"
	"sort"
	"strings"
)

type importSet struct {
	byPath map[string]string
	used   map[string]bool
}

func newImportSet(paths []string, names map[string]string) *importSet {
	set := &importSet{byPath: map[string]string{}, used: map[string]bool{}}
	sort.Strings(paths)
	taken := map[string]bool{}
	for _, path := range paths {
		name := names[path]
		if name == "" {
			name = filepath.Base(path)
		}
		candidate := name
		if taken[candidate] {
			candidate = strings.ToLower(strings.NewReplacer("-", "", ".", "", "/", "").Replace(pathPrefix(path)))
		}
		for i := 2; taken[candidate]; i++ {
			candidate = fmt.Sprintf("%s%d", name, i)
		}
		taken[candidate] = true
		set.byPath[path] = candidate
	}
	return set
}

func (s *importSet) use(path string) string {
	s.used[path] = true
	return s.byPath[path]
}

func render(pkgName string, syms []*symbol, names map[string]string, res *Result) ([]byte, error) {
	paths := map[string]bool{}
	for _, s := range syms {
		paths[s.pkg.ImportPath] = true
		for _, p := range s.imports {
			paths[p] = true
		}
	}
	list := make([]string, 0, len(paths))
	for p := range paths {
		list = append(list, p)
	}
	imports := newImportSet(list, names)

	var body bytes.Buffer
	w := func(format string, a ...any) { fmt.Fprintf(&body, format, a...) }

	var types_, consts, vars []string
	var funcs []string
	for _, s := range syms {
		q := imports.use(s.pkg.ImportPath)
		switch s.kind {
		case kindType:
			if s.tparams != nil && len(s.tparams.List) > 0 {
				decl, err := genericType(s, q, imports)
				if err != nil {
					res.Skipped = append(res.Skipped, qualified(s)+": "+err.Error())
					continue
				}
				types_ = append(types_, decl)
			} else {
				types_ = append(types_, fmt.Sprintf("%s = %s.%s", s.alias, q, s.name))
			}
		case kindConst:
			consts = append(consts, fmt.Sprintf("%s = %s.%s", s.alias, q, s.name))
		case kindVar:
			vars = append(vars, fmt.Sprintf("%s = %s.%s", s.alias, q, s.name))
		case kindFunc:
			if s.tparams != nil && len(s.tparams.List) > 0 {
				decl, err := genericFunc(s, q, imports)
				if err != nil {
					res.Skipped = append(res.Skipped, qualified(s)+": "+err.Error())
					continue
				}
				funcs = append(funcs, decl)
			} else {
				vars = append(vars, fmt.Sprintf("%s = %s.%s", s.alias, q, s.name))
			}
		}
	}
	res.Aliases = len(types_) + len(consts) + len(vars) + len(funcs)

	block := func(keyword string, lines []string) {
		if len(lines) == 0 {
			return
		}
		w("%s (\n", keyword)
		for _, l := range lines {
			w("\t%s\n", l)
		}
		w(")\n\n")
	}
	block("type", types_)
	block("const", consts)
	block("var", vars)
	for _, f := range funcs {
		w("%s\n\n", f)
	}

	var out bytes.Buffer
	fmt.Fprintf(&out, "%s\n\n", GeneratedHeader)
	fmt.Fprintf(&out, "package %s\n\n", pkgName)
	usedPaths := make([]string, 0, len(imports.used))
	for p := range imports.used {
		usedPaths = append(usedPaths, p)
	}
	sort.Strings(usedPaths)
	if len(usedPaths) > 0 {
		fmt.Fprintf(&out, "import (\n")
		for _, p := range usedPaths {
			fmt.Fprintf(&out, "\t%s %q\n", imports.byPath[p], p)
		}
		fmt.Fprintf(&out, ")\n\n")
	}
	out.Write(body.Bytes())

	src, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated code: %w", err)
	}
	return src, nil
}

func printNode(n any) string {
	var b bytes.Buffer
	printer.Fprint(&b, token.NewFileSet(), n)
	return b.String()
}
