package reference

// ReferencePackage is one documented package.
type ReferencePackage struct {
	// Path is the package directory relative to the repository root, ""
	// for the root package.
	Path          string
	Name          string
	Synopsis      string
	Documentation []CommentBlock
	// Groups hold the declarations of each source file, in file order.
	Groups []ReferenceGroup
}

// ReferenceGroup is the declarations of one source file.
type ReferenceGroup struct {
	File  string
	Items []ReferenceItem
}

// ReferenceItem is one exported declaration.
type ReferenceItem struct {
	Kind          DeclarationKind
	Name          string
	Declaration   string
	Documentation []CommentBlock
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

// Declarations counts the package's documented declarations.
func (documented ReferencePackage) Declarations() int {
	count := 0
	for _, group := range documented.Groups {
		count += len(group.Items)
	}
	return count
}
