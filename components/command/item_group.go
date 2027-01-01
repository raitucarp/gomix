package command

import "github.com/raitucarp/gomix/element"

// ItemGroupComponent is a labelled group of commands.
type ItemGroupComponent struct {
	element *element.HtmlElement
	label   *element.HtmlElement
	entries []*ItemComponent
}

// ItemGroup renders commands under a heading. The heading hides with the
// group when typing filters out all of its commands.
func ItemGroup(label string, items ...*ItemComponent) *ItemGroupComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partItemGroup)
	theElement.Role("group")
	theElement.AddAttribute("data-option-group", "")
	heading := element.Div(element.Text(label)).Element()
	recipe.Part(heading, partItemGroupLabel)
	theElement.Children(heading)
	for _, item := range items {
		theElement.Children(item.element)
	}
	return &ItemGroupComponent{element: theElement, label: heading, entries: items}
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *element.HtmlElement { return group.element }
