package listbox

import "strconv"

// ItemGroupComponent is a labelled group of options.
type ItemGroupComponent struct {
	element *HtmlElement
	label   *HtmlElement
	entries []*ItemComponent
}

// ItemGroup renders options under a heading.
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

// name gives the group's heading an id and labels the group with it.
func (group *ItemGroupComponent) name(identifier string, index int) {
	id := identifier + "-group-" + strconv.Itoa(index)
	group.label.Id(id)
	group.element.Aria("labelledby", id)
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *HtmlElement { return group.element }
