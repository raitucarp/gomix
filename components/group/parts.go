package group

import "github.com/raitucarp/gomix/components/ui"

// partItem is the class each child of a group gets. Children keep their
// own data-part, since they are often other components.
const partItem = "item"

// The variant keys of a group's root.
const (
	keyAttached ui.VariantKey = "attached"
	keyGrow     ui.VariantKey = "grow"
)

// The variant keys of a group's children, named apart from the root's so
// they never clash with a child component's own attributes.
const (
	keyItemPosition    ui.VariantKey = "group-position"
	keyItemAttached    ui.VariantKey = "group-attached"
	keyItemOrientation ui.VariantKey = "group-orientation"
	keyItemGrow        ui.VariantKey = "group-grow"
)

// The positions of a child in a group.
const (
	positionFirst  = "first"
	positionMiddle = "middle"
	positionLast   = "last"
	positionOnly   = "only"
)
