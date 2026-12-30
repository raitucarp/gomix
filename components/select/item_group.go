package selectbox

// ItemGroupComponent is a labelled group of options.
type ItemGroupComponent struct {
	optgroup *HtmlElement
	element  *HtmlElement
	label    *HtmlElement
	entries  []*ItemComponent
}

// ItemGroup renders options under a heading: an optgroup in the native
// select and a labelled group in the scripted picker.
func ItemGroup(label string, items ...*ItemComponent) *ItemGroupComponent {
	optgroup := OptGroup().Label(label).Element()
	element := Div().Element()
	recipe.Part(element, partItemGroup)
	element.Role("group")
	element.AddAttribute("data-option-group", "")
	heading := Div(Text(label)).Element()
	recipe.Part(heading, partItemGroupLabel)
	element.Children(heading)
	for _, item := range items {
		optgroup.Children(item.option)
		element.Children(item.element)
	}
	return &ItemGroupComponent{optgroup: optgroup, element: element, label: heading, entries: items}
}

// Element returns the group of the scripted picker.
func (group *ItemGroupComponent) Element() *HtmlElement { return group.element }
