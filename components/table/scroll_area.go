package table

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/element"
)

// ScrollAreaComponent lets a table scroll inside the page when it is wider
// or taller than the room it has.
type ScrollAreaComponent struct {
	element *element.HtmlElement
}

// ScrollArea renders a scrolling frame around table. Give it a maximum
// height, with utility styles, to scroll the rows under a sticky header.
// It is a focusable region, so keyboard users can scroll it too.
func ScrollArea(table *RootComponent) *ScrollAreaComponent {
	element := element.Div(table.element).Element()
	recipe.Part(element, partScrollArea)
	element.Role("region")
	element.TabIndex(0)
	return &ScrollAreaComponent{element: element}
}

// Label names the scrolling region for assistive technology, such as the
// table's caption.
func (area *ScrollAreaComponent) Label(text string) *ScrollAreaComponent {
	area.element.Aria("label", text)
	return area
}

// Element returns the scroll area's element.
func (area *ScrollAreaComponent) Element() *element.HtmlElement { return area.element }

// Component returns the scroll area for utility styles, such as a maximum
// height.
func (area *ScrollAreaComponent) Component() *components.Comp {
	return &components.Comp{El: area.element}
}
