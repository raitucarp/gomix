package list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// ItemComponent is one item of a list.
type ItemComponent struct {
	element   *element.HtmlElement
	decorated bool
}

// Item renders a list item holding children, which may include a nested
// list.
func Item(children ...components.IsComponent) *ItemComponent {
	element := element.Li().Element()
	recipe.Part(element, partItem)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &ItemComponent{element: element}
}

// Indicator draws one of the built-in icons before the item in place of
// its marker.
func (item *ItemComponent) Indicator(indicator Indicator) *ItemComponent {
	name, found := indicatorGlyphs[indicator]
	if !found {
		return item
	}
	return item.Icon(glyph.Render(name))
}

// Icon draws icon before the item in place of its marker, for icons from
// an icon module (LuRocket(), FaStar(), ...). The icon is decorative and
// hidden from assistive technology.
func (item *ItemComponent) Icon(icon components.IsComponent) *ItemComponent {
	indicator := element.Span(icon.Element()).Element()
	indicator.Aria("hidden", "true")
	recipe.Part(indicator, partIndicator)

	node := item.element.GetNode()
	if item.decorated {
		node.RemoveChild(node.FirstChild)
	}
	node.InsertBefore(indicator.GetNode(), node.FirstChild)
	item.decorated = true
	return item
}

// Element returns the item's element.
func (item *ItemComponent) Element() *element.HtmlElement { return item.element }
