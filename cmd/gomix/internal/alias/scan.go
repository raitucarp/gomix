package alias

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

type kind int

const (
	kindType kind = iota
	kindFunc
	kindConst
	kindVar
)

type symbol struct {
	kind    kind
	name    string // name in the source package
	pkg     *pkgInfo
	desired string // alias name before conflict resolution
	alias   string // final alias name
	spec    *ast.TypeSpec
	fn      *ast.FuncType
	tparams *ast.FieldList
	imports map[string]string // file-local import name -> path
}

// scanTarget returns the top-level names declared by the target package's
// own files (excluding the output file) and its package name.
func scanTarget(dir, output string) (map[string]bool, string, error) {
	names := map[string]bool{}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, "", err
	}
	pkgName := ""
	fset := token.NewFileSet()
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") || n == output {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, "", err
		}
		if pkgName == "" {
			pkgName = f.Name.Name
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					names[d.Name.Name] = true
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						names[s.Name.Name] = true
					case *ast.ValueSpec:
						for _, id := range s.Names {
							names[id.Name] = true
						}
					}
				}
			}
		}
	}
	return names, pkgName, nil
}

func scanPackage(fset *token.FileSet, p *pkgInfo) ([]*symbol, map[string]bool, error) {
	var syms []*symbol
	paths := map[string]bool{}
	for _, file := range p.GoFiles {
		f, err := parser.ParseFile(fset, filepath.Join(p.Dir, file), nil, parser.SkipObjectResolution|parser.ParseComments)
		if err != nil {
			return nil, nil, err
		}
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if rest, ok := strings.CutPrefix(c.Text, Directive+" "); ok {
					p.directive = strings.TrimSpace(rest)
				}
			}
		}
		imports := map[string]string{} // explicit local name or path -> path
		for _, imp := range f.Imports {
			path := strings.Trim(imp.Path.Value, `"`)
			paths[path] = true
			if imp.Name != nil {
				imports[imp.Name.Name] = path
			} else {
				imports["\x00"+path] = path // resolved to the package name later
			}
		}
		add := func(s *symbol) {
			s.pkg = p
			s.imports = imports
			syms = append(syms, s)
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					add(&symbol{kind: kindFunc, name: d.Name.Name, fn: d.Type, tparams: d.Type.TypeParams})
				}
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							add(&symbol{kind: kindType, name: s.Name.Name, spec: s, tparams: s.TypeParams})
						}
					case *ast.ValueSpec:
						k := kindVar
						if d.Tok == token.CONST {
							k = kindConst
						}
						for _, id := range s.Names {
							if id.IsExported() {
								add(&symbol{kind: k, name: id.Name})
							}
						}
					}
				}
			}
		}
	}
	return syms, paths, nil
}

func resolveImports(raw map[string]string, names map[string]string) map[string]string {
	out := map[string]string{}
	for key, path := range raw {
		if strings.HasPrefix(key, "\x00") {
			if name, ok := names[path]; ok {
				out[name] = path
			}
			continue
		}
		out[key] = path
	}
	return out
}
