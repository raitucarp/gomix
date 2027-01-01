package vstack

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/stack"
)

// Root renders children in a column, centred horizontally, with even
// space between them. It is a Stack, so every Stack option applies.
func Root(children ...components.IsComponent) *stack.RootComponent {
	return stack.Root(children...).DirectionColumn().AlignCenter()
}
