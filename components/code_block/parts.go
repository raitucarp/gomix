package code_block

// The parts of a code block, each a class and data-part on its element.
// Lines and line numbers get only their class, since a block has many.
const (
	partHeader      = "header"
	partTitle       = "title"
	partCopyTrigger = "copy-trigger"
	partCopyIcon    = "copy-icon"
	partCopiedIcon  = "copied-icon"
	partCopyStatus  = "copy-status"
	partContent     = "content"
	partCode        = "code"
	partLine        = "line"
	partLineNumber  = "line-number"
)

// The copy button's label, and what is announced once the code is copied.
const (
	copyLabel   = "Copy code"
	copiedLabel = "Copied"
)

// keyWrap is the variant key that wraps long lines, rendered as data-wrap.
const keyWrap VariantKey = "wrap"
