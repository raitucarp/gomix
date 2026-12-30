package site

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"strings"
)

// SourceFile returns a file of files, such as the embedded sources of a
// tutorial module, for CodeListing. It panics if the file is missing, so a
// renamed file fails the build of the site rather than a reader.
func SourceFile(files fs.FS, name string) string {
	content, err := fs.ReadFile(files, name)
	if err != nil {
		panic("no source file " + name + ": " + err.Error())
	}
	return strings.TrimRight(string(content), "\n")
}

// SourceExcerpt returns the declaration of name in a Go file of files, with
// its doc comment, exactly as written: a function, a method (written
// "Type.Method"), a type, or the var or const block that declares name. It
// panics if the declaration is missing.
func SourceExcerpt(files fs.FS, file string, name string) string {
	source := SourceFile(files, file)
	fileSet := token.NewFileSet()
	parsed, err := parser.ParseFile(fileSet, file, source, parser.ParseComments)
	if err != nil {
		panic("cannot parse " + file + ": " + err.Error())
	}
	for _, declaration := range parsed.Decls {
		if declares(declaration, name) {
			start := declaration.Pos()
			if comment := documentation(declaration); comment != nil {
				start = comment.Pos()
			}
			return source[fileSet.Position(start).Offset:fileSet.Position(declaration.End()).Offset]
		}
	}
	panic("no declaration " + name + " in " + file)
}

// declares reports whether a top-level declaration declares name.
func declares(declaration ast.Decl, name string) bool {
	switch declared := declaration.(type) {
	case *ast.FuncDecl:
		if declared.Recv == nil || len(declared.Recv.List) == 0 {
			return declared.Name.Name == name
		}
		return receiverName(declared.Recv.List[0].Type)+"."+declared.Name.Name == name
	case *ast.GenDecl:
		for _, specification := range declared.Specs {
			switch specified := specification.(type) {
			case *ast.TypeSpec:
				if specified.Name.Name == name {
					return true
				}
			case *ast.ValueSpec:
				for _, identifier := range specified.Names {
					if identifier.Name == name {
						return true
					}
				}
			}
		}
	}
	return false
}

// receiverName is the type name of a method receiver, without a pointer.
func receiverName(expression ast.Expr) string {
	switch receiver := expression.(type) {
	case *ast.StarExpr:
		return receiverName(receiver.X)
	case *ast.Ident:
		return receiver.Name
	case *ast.IndexExpr:
		return receiverName(receiver.X)
	}
	return ""
}

// documentation is the doc comment of a declaration, if it has one.
func documentation(declaration ast.Decl) *ast.CommentGroup {
	switch declared := declaration.(type) {
	case *ast.FuncDecl:
		return declared.Doc
	case *ast.GenDecl:
		return declared.Doc
	}
	return nil
}
