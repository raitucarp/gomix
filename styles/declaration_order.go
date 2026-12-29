package styles

import (
	"cmp"
	"slices"
	"strings"
)

// orderDeclarations puts each shorthand before its longhands, so that a
// longhand overrides the shorthand whatever order the utilities were given
// in: P(4) with Px(2) pads 2 steps inline and 4 steps on the block sides.
// Declarations of the same depth keep their order, so the later of two
// declarations of one property still wins.
func orderDeclarations(declarations string) string {
	list := splitDeclarations(declarations)
	slices.SortStableFunc(list, func(a, b string) int {
		return cmp.Compare(shorthandDepth[propertyOf(a)], shorthandDepth[propertyOf(b)])
	})
	return strings.Join(list, ";")
}

// propertyOf returns the property name of a declaration.
func propertyOf(declaration string) string {
	property, _, _ := strings.Cut(declaration, ":")
	return strings.TrimSpace(property)
}

// splitDeclarations splits "a:1;b:url(x;y)" at the semicolons that end a
// declaration, leaving those inside parentheses or quotes, and drops empty
// declarations.
func splitDeclarations(declarations string) []string {
	var list []string
	depth, quote, start := 0, rune(0), 0
	for i, character := range declarations {
		switch {
		case quote != 0:
			if character == quote {
				quote = 0
			}
		case character == '"' || character == '\'':
			quote = character
		case character == '(':
			depth++
		case character == ')':
			depth--
		case character == ';' && depth == 0:
			list = appendDeclaration(list, declarations[start:i])
			start = i + 1
		}
	}
	return appendDeclaration(list, declarations[start:])
}

func appendDeclaration(list []string, declaration string) []string {
	if strings.TrimSpace(declaration) == "" {
		return list
	}
	return append(list, declaration)
}
