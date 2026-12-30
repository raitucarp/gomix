package menu

// ItemComponent is an action in the menu.
type ItemComponent struct {
	element *HtmlElement
}

// Item renders an action. value names it in data-value. Choosing it runs
// its click handlers and closes the menu.
func Item(value string, children ...IsComponent) *ItemComponent {
	element := newItem(partItem, "menuitem", value, children)
	return &ItemComponent{element: element}
}

// newItem renders a focusable item button with role.
func newItem(part string, role string, value string, children []IsComponent) *HtmlElement {
	element := Button().Type(ButtonTypeButton).Element()
	recipe.Part(element, part)
	element.Role(role)
	element.AddAttribute("data-value", value)
	element.TabIndex(-1)
	RovingItem(element)
	appendChildren(element, children)
	return element
}

// Href makes the item a link to address.
func (item *ItemComponent) Href(address string) *ItemComponent {
	item.element.As(A())
	item.element.RemoveAttribute("type")
	item.element.AddAttribute("href", address)
	return item
}

// Danger marks the item as destructive, such as Delete, in the error
// colour.
func (item *ItemComponent) Danger() *ItemComponent {
	item.element.AddAttributeBool("data-danger")
	return item
}

// Disabled keeps the item from being chosen or focused.
func (item *ItemComponent) Disabled() *ItemComponent {
	disable(item.element)
	return item
}

// disable turns an item off: a disabled button, or a link with no
// address.
func disable(element *HtmlElement) {
	if element.GetNode().Data == "a" {
		element.RemoveAttribute("href")
	} else {
		element.AddAttributeBool("disabled")
	}
	element.Aria("disabled", "true")
}

// Element returns the item's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }

// Component returns the item for utility styles.
func (item *ItemComponent) Component() *Comp { return &Comp{El: item.element} }
