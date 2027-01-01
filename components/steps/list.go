package steps

import (
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// ListComponent is the ordered list of steps.
type ListComponent struct {
	element *element.HtmlElement
	items   []*ItemComponent
}

// List renders the steps in order, numbering each one and joining each to
// the next with a separator.
func List(items ...*ItemComponent) *ListComponent {
	element := element.Ol().Element()
	recipe.Part(element, partList)
	for index, item := range items {
		item.number(index, index == len(items)-1)
		element.Children(item.element)
	}
	return &ListComponent{element: element, items: items}
}

// Element returns the list's element.
func (list *ListComponent) Element() *element.HtmlElement { return list.element }

// number gives an item its place: its index on every part tied to the
// step, its number in the indicator, and a separator unless it is last.
func (item *ItemComponent) number(index int, last bool) {
	position := strconv.Itoa(index)
	item.numeral.Children(element.Text(strconv.Itoa(index + 1)))
	parts := []*element.HtmlElement{item.element, item.trigger, item.indicator}
	if !last {
		separator := element.Div().Element()
		recipe.Part(separator, partSeparator)
		separator.Aria("hidden", "true")
		item.element.Children(separator)
		parts = append(parts, separator)
	}
	for _, part := range parts {
		part.AddAttribute("data-index", position)
		stateBinding.Bind(part)
	}
}
