package list

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"strconv"
)

// RootComponent is a list of items.
type RootComponent struct {
	element *element.HtmlElement
	items   []*ItemComponent
}

// Root renders an unordered list of items, with the browser's bullets
// until Marker or Indicator changes them. When every item already has an
// icon, the list draws no markers and leaves no room for them.
func Root(items ...*ItemComponent) *RootComponent {
	element := element.Ul().Element()
	recipe.Part(element, ui.RootPart)
	decorated := len(items) > 0
	for _, item := range items {
		element.Children(item.element)
		decorated = decorated && item.decorated
	}
	list := &RootComponent{element: element, items: items}
	if decorated {
		list.Marker(MarkerNone)
	}
	return list
}

// Ordered numbers the items: the list becomes an ol element.
func (list *RootComponent) Ordered() *RootComponent {
	list.element.ChangeTagName("ol")
	return list
}

// Start sets the number of an ordered list's first item.
func (list *RootComponent) Start(number int) *RootComponent {
	list.element.AddAttribute("start", strconv.Itoa(number))
	return list
}

// Marker sets the bullet or numbering style of the items.
func (list *RootComponent) Marker(marker MarkerStyle) *RootComponent {
	recipe.Set(list.element, keyMarker, string(marker))
	return list
}

// Indicator draws an icon before every item in place of the markers. An
// item's own Indicator or Icon takes precedence.
func (list *RootComponent) Indicator(indicator Indicator) *RootComponent {
	for _, item := range list.items {
		if !item.decorated {
			item.Indicator(indicator)
		}
	}
	return list.Marker(MarkerNone)
}

// Palette sets the colour of the markers and indicators.
func (list *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(list.element, palette)
	return list
}

// Element returns the list's element.
func (list *RootComponent) Element() *element.HtmlElement { return list.element }

// Component returns the list for utility styles.
func (list *RootComponent) Component() *components.Comp { return &components.Comp{El: list.element} }
