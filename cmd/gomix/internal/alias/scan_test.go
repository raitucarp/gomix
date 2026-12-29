package alias

import (
	"go/parser"
	"go/token"
	"testing"
)

func TestIsAliasFileRecognisesOnlyGeneratedAliases(t *testing.T) {
	parse := func(source string) bool {
		file, err := parser.ParseFile(token.NewFileSet(), "x.go", source, parser.ParseComments)
		if err != nil {
			t.Fatal(err)
		}
		return isAliasFile(file)
	}
	if !parse(GeneratedHeader + "\n\npackage accordion\n\nvar Flex = 1\n") {
		t.Error("a generated alias file was not recognised")
	}
	if parse("// Package accordion renders accordions.\npackage accordion\n") {
		t.Error("a hand-written file was taken for an alias file")
	}
}
