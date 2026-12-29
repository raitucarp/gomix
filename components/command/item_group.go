package command

// ItemGroupComponent is a labelled group of commands.
type ItemGroupComponent struct {
	element *HtmlElement
	label   *HtmlElement
	entries []*ItemComponent
}

// ItemGroup renders commands under a heading. The heading hides with the
// group when typing filters out all of its commands.
func ItemGroup(label string, items ...*ItemComponent) *ItemGroupComponent {
	element := Div().Element()
	recipe.Part(element, partItemGroup)
	element.Role("group")
	element.AddAttribute("data-option-group", "")
	heading := Div(Text(label)).Element()
	recipe.Part(heading, partItemGroupLabel)
	element.Children(heading)
	for _, item := range items {
		element.Children(item.element)
	}
	return &ItemGroupComponent{element: element, label: heading, entries: items}
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *HtmlElement { return group.element }
