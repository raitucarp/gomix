package checkbox_card

// AddonComponent is a footer under a card's main content.
type AddonComponent struct {
	element *HtmlElement
}

// Addon renders a footer across the bottom of the card, such as a price or
// a note.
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
