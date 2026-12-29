package hstack

// Root renders children in a row, centred vertically, with even space
// between them. It is a Stack, so every Stack option applies.
func Root(children ...IsComponent) *StackRootComponent {
	return Stack(children...).DirectionRow().AlignCenter()
}
