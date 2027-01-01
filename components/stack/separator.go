package stack

import "github.com/raitucarp/gomix/element"

// Separator draws a line between each pair of children: across a column,
// or down a row. Each line is an hr, so it is announced as a separator.
func (stack *RootComponent) Separator() *RootComponent {
	if len(stack.separators) > 0 {
		return stack
	}
	for _, child := range stack.children[min(1, len(stack.children)):] {
		separator := element.Hr().Element()
		recipe.Part(separator, partSeparator)
		orientSeparator(separator, stack.direction)
		stack.element.GetNode().InsertBefore(separator.GetNode(), child.GetNode())
		stack.separators = append(stack.separators, separator)
	}
	return stack
}

// orientSeparator makes a separator run across the stack's axis: a
// vertical line between children side by side.
func orientSeparator(separator *element.HtmlElement, direction Direction) {
	if direction.horizontal() {
		separator.Aria("orientation", "vertical")
	} else {
		separator.RemoveAttribute("aria-orientation")
	}
}
