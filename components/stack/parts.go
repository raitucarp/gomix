package stack

import "github.com/raitucarp/gomix/components/ui"

// The parts of a stack, each a class and data-part on its element.
const (
	partSeparator = "separator"
)

// The variant keys of a stack, each a data attribute on its root.
const (
	keyDirection ui.VariantKey = "direction"
	keyAlign     ui.VariantKey = "align"
	keyJustify   ui.VariantKey = "justify"
)
