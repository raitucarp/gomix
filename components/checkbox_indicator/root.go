package checkbox_indicator

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a checkbox indicator.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders an unchecked checkbox indicator.
func Root() *RootComponent {
	check := glyph.Render(ui.GlyphCheck)
	recipe.Part(check, partCheck)
	indeterminate := glyph.Render(ui.GlyphMinus)
	recipe.Part(indeterminate, partIndeterminate)

	element := element.Span(check, indeterminate).Element()
	recipe.Part(element, ui.RootPart)
	element.AddAttribute("data-state", stateUnchecked)
	element.Aria("hidden", "true")
	return &RootComponent{element: element}
}

// Checked draws the tick.
func (indicator *RootComponent) Checked() *RootComponent {
	indicator.element.AddAttribute("data-state", stateChecked)
	return indicator
}

// Indeterminate draws a dash, for a box standing for a group that is
// partly checked.
func (indicator *RootComponent) Indeterminate() *RootComponent {
	indicator.element.AddAttribute("data-state", stateIndeterminate)
	return indicator
}

// Disabled dims the checkbox indicator.
func (indicator *RootComponent) Disabled() *RootComponent {
	indicator.element.AddAttributeBool("data-disabled")
	return indicator
}

// Filled gives an unchecked box the page background, for a checkbox indicator
// on a tinted surface.
func (indicator *RootComponent) Filled() *RootComponent {
	recipe.Set(indicator.element, keyFilled, "true")
	return indicator
}

// Variant sets the checkbox indicator's look.
func (indicator *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(indicator.element, ui.KeyVariant, string(variant))
	return indicator
}

// Size sets the checkbox indicator's size.
func (indicator *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(indicator.element, ui.KeySize, string(size))
	return indicator
}

// Palette sets the colours of a checked checkbox indicator.
func (indicator *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(indicator.element, palette)
	return indicator
}

// Element returns the checkbox indicator's element.
func (indicator *RootComponent) Element() *element.HtmlElement { return indicator.element }

// Component returns the checkbox indicator for utility styles.
func (indicator *RootComponent) Component() *components.Comp {
	return &components.Comp{El: indicator.element}
}
