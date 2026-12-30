package input

// AddonComponent is a box attached to the side of an input, such as a
// unit, a currency or the start of an address.
type AddonComponent struct {
	element *HtmlElement
}

// Addon renders a box attached to the input: before it when given before
// the input in a Group, after it when given after.
func Addon(children ...IsComponent) *AddonComponent {
	element := Div().Element()
	recipe.Part(element, partAddon)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &AddonComponent{element: element}
}

// Element returns the addon's element.
func (addon *AddonComponent) Element() *HtmlElement { return addon.element }
