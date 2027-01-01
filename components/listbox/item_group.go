package listbox

import (
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// ItemGroupComponent is a labelled group of options.
type ItemGroupComponent struct {
	element *element.HtmlElement
	label   *element.HtmlElement
	entries []*ItemComponent
}

// ItemGroup renders options under a heading.
func ItemGroup(label string, items ...*ItemComponent) *ItemGroupComponent {
	theElement := element.Div().Element()
	recipe.Part(theElement, partItemGroup)
	theElement.RoleGroup()
	theElement.AddAttribute("data-option-group", "")
	heading := element.Div(element.Text(label)).Element()
	recipe.Part(heading, partItemGroupLabel)
	theElement.Children(heading)
	for _, item := range items {
		theElement.Children(item.element)
	}
	return &ItemGroupComponent{element: theElement, label: heading, entries: items}
}

// name gives the group's heading an id and labels the group with it.
func (group *ItemGroupComponent) name(identifier string, index int) {
	id := identifier + "-group-" + strconv.Itoa(index)
	group.label.Id(element.ElementIdentifier(id))
	group.element.AriaLabelledBy(element.ElementIdentifier(id))
}

// Element returns the group's element.
func (group *ItemGroupComponent) Element() *element.HtmlElement { return group.element }
