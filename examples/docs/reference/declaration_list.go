package reference

// declarationList shows declarations: each documented one in full, then
// the functions and methods without a doc comment as one compact list.
// Constants, variables and types without one still show their code, which
// may hold comments of its own.
func declarationList(documented ReferencePackage, items []ReferenceItem) []IsElement {
	var shown []IsElement
	var bare []ReferenceItem
	for _, item := range items {
		if len(item.Documentation) == 0 && (item.Kind == DeclarationFunction || item.Kind == DeclarationMethod) {
			bare = append(bare, item)
			continue
		}
		shown = append(shown, declaration(documented, item))
	}
	if len(bare) > 0 {
		shown = append(shown, compactList(bare))
	}
	return shown
}
