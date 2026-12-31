package reference

import "strings"

// shortSignature is a function or method as a compact list shows it:
// without the func keyword and the receiver, as in Px(step SpacingStep)
// ApplyProp.
func shortSignature(item ReferenceItem) string {
	declaration := strings.TrimPrefix(item.Declaration, "func ")
	if item.Kind == DeclarationMethod && strings.HasPrefix(declaration, "(") {
		if _, rest, found := strings.Cut(declaration, ") "); found {
			declaration = rest
		}
	}
	return declaration
}

// anchor is the id of a declaration on its package's page: its name, or
// the first of the names a constant or variable block declares.
func anchor(item ReferenceItem) string {
	first, _, _ := strings.Cut(item.Name, ",")
	return strings.TrimSpace(first)
}
