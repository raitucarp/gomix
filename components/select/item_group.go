package selectbox

import "github.com/raitucarp/gomix/element"

// ItemGroupComponent is a labelled group of options.
type ItemGroupComponent struct {
	optgroup *element.HtmlElement
	element  *element.HtmlElement
	label    *element.HtmlElement
	entries  []*ItemComponent
}

// ItemGroup renders options under a heading: an optgroup in the native
// select and a labelled group in the scripted picker.
func ItemGroup(label string, items ...*ItemComponent) *ItemGroupComponent {
	optgroup := element.OptGroup().Label(label).Element()
	theElement := element.Div().Element()
	recipe.Part(theElement, partItemGroup)
	theElement.Role("group")
	theElement.AddAttribute("data-option-group", "")
	heading := element.Div(element.Text(label)).Element()
	recipe.Part(heading, partItemGroupLabel)
	theElement.Children(heading)
	for _, item := range items {
		optgroup.Children(item.option)
		theElement.Children(item.element)
	}
	return &ItemGroupComponent{optgroup: optgroup, element: theElement, label: heading, entries: items}
}

// Element returns the group of the scripted picker.
func (group *ItemGroupComponent) Element() *element.HtmlElement { return group.element }
