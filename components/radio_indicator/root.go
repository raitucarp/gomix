package radio_indicator

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a radio indicator.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders an unchecked radio indicator.
func Root() *RootComponent {
	dot := element.Span().Element()
	recipe.Part(dot, partDot)

	element := element.Span(dot).Element()
	recipe.Part(element, ui.RootPart)
	element.AddAttribute("data-state", stateUnchecked)
	element.Aria("hidden", "true")
	return &RootComponent{element: element}
}

// Checked draws the dot.
func (indicator *RootComponent) Checked() *RootComponent {
	indicator.element.AddAttribute("data-state", stateChecked)
	return indicator
}

// Disabled dims the radio indicator.
func (indicator *RootComponent) Disabled() *RootComponent {
	indicator.element.AddAttributeBool("data-disabled")
	return indicator
}

// Filled gives an unchecked circle the page background, for a radio indicator
// on a tinted surface.
func (indicator *RootComponent) Filled() *RootComponent {
	recipe.Set(indicator.element, keyFilled, "true")
	return indicator
}

// Variant sets the radio indicator's look.
func (indicator *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(indicator.element, ui.KeyVariant, string(variant))
	return indicator
}

// Size sets the radio indicator's size.
func (indicator *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(indicator.element, ui.KeySize, string(size))
	return indicator
}

// Palette sets the colours of a checked radio indicator.
func (indicator *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(indicator.element, palette)
	return indicator
}

// Element returns the radio indicator's element.
func (indicator *RootComponent) Element() *element.HtmlElement { return indicator.element }

// Component returns the radio indicator for utility styles.
func (indicator *RootComponent) Component() *components.Comp {
	return &components.Comp{El: indicator.element}
}
