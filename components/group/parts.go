package group

// partItem is the class each child of a group gets. Children keep their
// own data-part, since they are often other components.
const partItem = "item"

// The variant keys of a group's root.
const (
	keyAttached VariantKey = "attached"
	keyGrow     VariantKey = "grow"
)

// The variant keys of a group's children, named apart from the root's so
// they never clash with a child component's own attributes.
const (
	keyItemPosition    VariantKey = "group-position"
	keyItemAttached    VariantKey = "group-attached"
	keyItemOrientation VariantKey = "group-orientation"
	keyItemGrow        VariantKey = "group-grow"
)

// The positions of a child in a group.
const (
	positionFirst  = "first"
	positionMiddle = "middle"
	positionLast   = "last"
	positionOnly   = "only"
)
