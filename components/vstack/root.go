package vstack

// Root renders children in a column, centred horizontally, with even
// space between them. It is a Stack, so every Stack option applies.
func Root(children ...IsComponent) *StackRootComponent {
	return Stack(children...).DirectionColumn().AlignCenter()
}
