package code_block

// tokenKind is the kind of a highlighted token. Each kind is a class,
// gomix-code-block__<kind>, coloured by the recipe.
type tokenKind string

const (
	kindPlain       tokenKind = ""
	kindKeyword     tokenKind = "keyword"
	kindType        tokenKind = "type"
	kindFunction    tokenKind = "function"
	kindBuiltin     tokenKind = "builtin"
	kindConstant    tokenKind = "constant"
	kindString      tokenKind = "string"
	kindNumber      tokenKind = "number"
	kindComment     tokenKind = "comment"
	kindOperator    tokenKind = "operator"
	kindPunctuation tokenKind = "punctuation"
	kindTag         tokenKind = "tag"
	kindAttribute   tokenKind = "attribute"
	kindDeleted     tokenKind = "deleted"
	kindInserted    tokenKind = "inserted"
	kindHeading     tokenKind = "heading"
	kindEmphasis    tokenKind = "emphasis"
	kindStrong      tokenKind = "strong"
)

// segment is a run of code of one kind.
type segment struct {
	kind tokenKind
	text string
}
