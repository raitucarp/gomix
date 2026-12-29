package main

// referencePackage is one package of the reference.
type referencePackage struct {
	path          string // relative to the repository root; "" for gomix itself
	name          string
	synopsis      string
	documentation []commentBlock
	groups        []referenceGroup
}

// referenceGroup is the declarations of one source file.
type referenceGroup struct {
	file  string
	items []referenceItem
}

// referenceItem is one declaration.
type referenceItem struct {
	kind          string // const, var, type, func, method
	name          string
	declaration   string
	documentation []commentBlock
}

// commentBlock is one block of a doc comment.
type commentBlock struct {
	kind  string // paragraph, heading, code, list
	text  string
	items []string
}
