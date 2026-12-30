package reference

// ReferencePackage is one documented package, its declarations ordered as
// go doc orders them: constants, variables, functions, then each type with
// the declarations that belong to it.
type ReferencePackage struct {
	// Path is the package directory relative to the repository root, ""
	// for the root package.
	Path          string
	Name          string
	Synopsis      string
	Documentation []CommentBlock
	Constants     []ReferenceItem
	Variables     []ReferenceItem
	Functions     []ReferenceItem
	Types         []ReferenceType
}

// ReferenceType is a type with its constants and variables, the functions
// that make one, and its methods.
type ReferenceType struct {
	ReferenceItem
	Constants    []ReferenceItem
	Variables    []ReferenceItem
	Constructors []ReferenceItem
	Methods      []ReferenceItem
}

// ReferenceItem is one exported declaration.
type ReferenceItem struct {
	Kind          DeclarationKind
	Name          string
	Declaration   string
	Documentation []CommentBlock
	// File and Line place the declaration in its package's directory.
	File string
	Line int
}

// DeclarationKind is the kind of a declaration.
type DeclarationKind string

const (
	DeclarationConstant DeclarationKind = "const"
	DeclarationVariable DeclarationKind = "var"
	DeclarationType     DeclarationKind = "type"
	DeclarationFunction DeclarationKind = "func"
	DeclarationMethod   DeclarationKind = "method"
)

// CommentBlock is one block of a doc comment.
type CommentBlock struct {
	Kind  CommentBlockKind
	Text  string
	Items []string
}

// CommentBlockKind is the kind of a doc comment block.
type CommentBlockKind string

const (
	BlockParagraph CommentBlockKind = "paragraph"
	BlockHeading   CommentBlockKind = "heading"
	BlockCode      CommentBlockKind = "code"
	BlockList      CommentBlockKind = "list"
)

// ImportPath returns the package's import path.
func (documented ReferencePackage) ImportPath() string {
	if documented.Path == "" {
		return "github.com/raitucarp/gomix"
	}
	return "github.com/raitucarp/gomix/" + documented.Path
}

// Slug is the package's path below /reference/.
func (documented ReferencePackage) Slug() string {
	if documented.Path == "" {
		return "gomix"
	}
	return documented.Path
}

// Items lists every declaration of the package, each type followed by
// its own.
func (documented ReferencePackage) Items() []ReferenceItem {
	items := append(append(append([]ReferenceItem{}, documented.Constants...), documented.Variables...), documented.Functions...)
	for _, typ := range documented.Types {
		items = append(items, typ.ReferenceItem)
		items = append(append(append(append(items, typ.Constants...), typ.Variables...), typ.Constructors...), typ.Methods...)
	}
	return items
}

// Declarations counts the package's documented declarations.
func (documented ReferencePackage) Declarations() int {
	return len(documented.Items())
}

// FunctionCount counts the package's functions, those that make one of its
// types included.
func (documented ReferencePackage) FunctionCount() int {
	count := len(documented.Functions)
	for _, typ := range documented.Types {
		count += len(typ.Constructors)
	}
	return count
}

// MethodCount counts the methods of the package's types.
func (documented ReferencePackage) MethodCount() int {
	count := 0
	for _, typ := range documented.Types {
		count += len(typ.Methods)
	}
	return count
}
