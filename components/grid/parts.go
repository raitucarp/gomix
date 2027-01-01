package grid

import "github.com/raitucarp/gomix/components/ui"

// The parts of a grid, each a class and data-part on its element.
const (
	partItem = "item"
)

// The variant keys of a grid, each a data attribute on its root.
const (
	keyAutoFlow ui.VariantKey = "auto-flow"
	keyAlign    ui.VariantKey = "align"
	keyInline   ui.VariantKey = "inline"
)
