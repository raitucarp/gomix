package treeview

import "strings"

// identifier derives the tree's id from its name, keeping the
// letters, digits, dashes and underscores, so that ids and anchor names
// stay valid and stable across renders.
func identifier(name string) string {
	var id strings.Builder
	id.WriteString("gomix-tree-view-")
	for _, letter := range name {
		switch {
		case letter >= 'a' && letter <= 'z', letter >= 'A' && letter <= 'Z', letter >= '0' && letter <= '9', letter == '-', letter == '_':
			id.WriteRune(letter)
		default:
			id.WriteByte('-')
		}
	}
	return id.String()
}
