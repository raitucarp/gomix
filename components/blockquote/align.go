package blockquote

import "github.com/raitucarp/gomix/components/ui"

// Alignment is where a quotation's lines sit.
type Alignment string

const (
	AlignStart  Alignment = "start"
	AlignCenter Alignment = "center"
	AlignEnd    Alignment = "end"
)

// keyAlign is the variant key of the alignment, rendered as data-align.
const keyAlign ui.VariantKey = "align"
