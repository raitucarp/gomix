package hstack

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/stack"
)

// Root renders children in a row, centred vertically, with even space
// between them. It is a Stack, so every Stack option applies.
func Root(children ...components.IsComponent) *stack.RootComponent {
	return stack.Root(children...).DirectionRow().AlignCenter()
}
