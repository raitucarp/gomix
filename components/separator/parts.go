package separator

// The parts of a labelled separator, each a class and data-part on its
// element.
const (
	partLine  = "line"
	partLabel = "label"
)

// keyLabelled is the variant key of a separator with a label.
const keyLabelled VariantKey = "labelled"

// thickness is the custom property each size sets and each line draws
// with.
const thickness Token = "separator-thickness"
