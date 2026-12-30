package blockquote

// Alignment is where a quotation's lines sit.
type Alignment string

const (
	AlignStart  Alignment = "start"
	AlignCenter Alignment = "center"
	AlignEnd    Alignment = "end"
)

// keyAlign is the variant key of the alignment, rendered as data-align.
const keyAlign VariantKey = "align"
