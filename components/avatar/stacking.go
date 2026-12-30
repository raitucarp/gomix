package avatar

// Stacking is which avatar of a group is drawn on top where they overlap.
type Stacking string

const (
	// StackingLastOnTop draws each avatar over the one before it.
	StackingLastOnTop Stacking = "last-on-top"
	// StackingFirstOnTop draws each avatar under the one before it.
	StackingFirstOnTop Stacking = "first-on-top"
)
