package stack

// RootComponent is a stack.
type RootComponent struct {
	element    *HtmlElement
	children   []*HtmlElement
	separators []*HtmlElement
	direction  Direction
}

// Root renders children in a column, with even space between them.
func Root(children ...IsComponent) *RootComponent {
	stack := &RootComponent{element: Div().Element(), direction: DirectionColumn}
	recipe.Part(stack.element, RootPart)
	for _, child := range children {
		// Some components build a new element on every call, so ask once.
		element := child.Element()
		stack.element.Children(element)
		stack.children = append(stack.children, element)
	}
	return stack
}

// Direction sets the axis the children are stacked along.
func (stack *RootComponent) Direction(direction Direction) *RootComponent {
	stack.direction = direction
	recipe.Set(stack.element, keyDirection, string(direction))
	for _, separator := range stack.separators {
		orientSeparator(separator, direction)
	}
	return stack
}

// Align places the children across the axis.
func (stack *RootComponent) Align(align Align) *RootComponent {
	recipe.Set(stack.element, keyAlign, string(align))
	return stack
}

// Justify places the children along the axis.
func (stack *RootComponent) Justify(justify Justify) *RootComponent {
	recipe.Set(stack.element, keyJustify, string(justify))
	return stack
}

// Gap sets the space between children, in spacing units.
func (stack *RootComponent) Gap(units int) *RootComponent {
	stack.element.Style(Gap(units))
	return stack
}

// Element returns the stack's element.
func (stack *RootComponent) Element() *HtmlElement { return stack.element }

// Component returns the stack for utility styles.
func (stack *RootComponent) Component() *Comp { return &Comp{El: stack.element} }
