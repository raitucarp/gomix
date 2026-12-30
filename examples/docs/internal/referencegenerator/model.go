package main

// referencePackage is one package of the reference, its declarations
// ordered as go doc orders them: constants, variables, functions, then
// each type with the declarations that belong to it.
type referencePackage struct {
	path          string // relative to the repository root; "" for gomix itself
	name          string
	synopsis      string
	documentation []commentBlock
	constants     []referenceItem
	variables     []referenceItem
	functions     []referenceItem
	types         []referenceType
}

// referenceType is a type with its constants and variables, the functions
// that make one, and its methods.
type referenceType struct {
	item         referenceItem
	constants    []referenceItem
	variables    []referenceItem
	constructors []referenceItem
	methods      []referenceItem
}

// referenceItem is one declaration.
type referenceItem struct {
	kind          string // const, var, type, func, method
	name          string
	declaration   string
	documentation []commentBlock
	file          string // the source file's name, in the package directory
	line          int
}

// commentBlock is one block of a doc comment.
type commentBlock struct {
	kind  string // paragraph, heading, code, list
	text  string
	items []string
}
