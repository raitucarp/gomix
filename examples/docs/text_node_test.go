package main

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// layoutComponents lay out each child as a box of its own. Text is a bare
// text node, and text nodes side by side merge into one run of text, so in
// these the children run together on one line.
var layoutComponents = map[string]bool{
	"Stack": true, "HStack": true, "VStack": true, "Box": true, "Center": true, "Flex": true,
	"Grid": true, "SimpleGrid": true, "Wrap": true, "Group": true, "Container": true, "ScrollArea": true,
}

func TestNoTextNodesSideBySideInALayout(t *testing.T) {
	files := token.NewFileSet()
	filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if entry.IsDir() && (entry.Name() == "dist" || entry.Name() == "internal") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "alias.go") || strings.HasSuffix(path, "_sources.go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(files, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, isCall := node.(*ast.CallExpr)
			if !isCall || !layoutComponents[calledName(call)] {
				return true
			}
			for index := 1; index < len(call.Args); index++ {
				if isTextNode(call.Args[index-1]) && isTextNode(call.Args[index]) {
					t.Errorf("%s: %s gets text nodes side by side, which run together; wrap each in StyledText",
						files.Position(call.Pos()), calledName(call))
					break
				}
			}
			return true
		})
		return nil
	})
}

func calledName(call *ast.CallExpr) string {
	if name, isName := call.Fun.(*ast.Ident); isName {
		return name.Name
	}
	return ""
}

func isTextNode(expression ast.Expr) bool {
	call, isCall := expression.(*ast.CallExpr)
	return isCall && calledName(call) == "Text"
}
