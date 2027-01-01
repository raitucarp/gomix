package indicator

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
)

// RootComponent is an indicator.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders children pinned to the top end corner of the nearest
// positioned ancestor, centred on the corner.
func Root(children ...components.IsComponent) *RootComponent {
	indicator := &RootComponent{element: element.Div().Element()}
	recipe.Part(indicator.element, ui.RootPart)
	for _, child := range children {
		indicator.element.Children(child.Element())
	}
	return indicator
}

// Placement sets the corner or edge the indicator is pinned to.
func (indicator *RootComponent) Placement(placement Placement) *RootComponent {
	recipe.Set(indicator.element, keyPlacement, string(placement))
	return indicator
}

// Offset moves the indicator towards the middle of its parent by a number of
// spacing units on both axes, as for a badge on a round avatar.
func (indicator *RootComponent) Offset(units int) *RootComponent {
	indicator.element.Style(styles.Mx(units), styles.My(units))
	return indicator
}

// OffsetX moves the indicator towards the middle horizontally, in spacing
// units.
func (indicator *RootComponent) OffsetX(units int) *RootComponent {
	indicator.element.Style(styles.Mx(units))
	return indicator
}

// OffsetY moves the indicator towards the middle vertically, in spacing
// units.
func (indicator *RootComponent) OffsetY(units int) *RootComponent {
	indicator.element.Style(styles.My(units))
	return indicator
}

// Element returns the indicator's element.
func (indicator *RootComponent) Element() *element.HtmlElement { return indicator.element }

// Component returns the indicator for utility styles.
func (indicator *RootComponent) Component() *components.Comp {
	return &components.Comp{El: indicator.element}
}
