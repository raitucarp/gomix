package menu

// ItemGroupComponent is a set of related items under a label.
type ItemGroupComponent struct {
	element *HtmlElement
}

// ItemGroup renders a set of related items. Start it with an item group
// label, which names it.
func ItemGroup(children ...IsComponent) *ItemGroupComponent {
	element := Div().Element()
	recipe.Part(element, partItemGroup)
	element.Role("group")
	appendChildren(element, children)
	return &ItemGroupComponent{element: element}
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *HtmlElement { return group.element }
