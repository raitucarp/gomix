package color_swatch

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/styles"
	"github.com/raitucarp/gomix/value"
)

// RootComponent is a colour swatch.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a swatch of color, any CSS colour: "#3b82f6",
// "rgb(59 130 246 / 50%)", "hsl(217 91% 60%)" or a name.
func Root(color string) *RootComponent {
	element := element.Span().Element()
	recipe.Part(element, ui.RootPart)
	element.Role("img")
	element.Aria("label", color)
	element.AddAttribute("data-value", color)
	element.Style(styles.TextColor(value.Literal(color)))
	return &RootComponent{element: element}
}

// Label names the swatch for assistive technology in place of its colour
// value, e.g. "Brand blue".
func (swatch *RootComponent) Label(label string) *RootComponent {
	swatch.element.Aria("label", label)
	return swatch
}

// Size sets the swatch's size.
func (swatch *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(swatch.element, ui.KeySize, string(size))
	return swatch
}

// Shape sets the swatch's outline.
func (swatch *RootComponent) Shape(shape Shape) *RootComponent {
	recipe.Set(swatch.element, keyShape, string(shape))
	return swatch
}

// Element returns the swatch's element.
func (swatch *RootComponent) Element() *element.HtmlElement { return swatch.element }

// Component returns the swatch for utility styles.
func (swatch *RootComponent) Component() *components.Comp {
	return &components.Comp{El: swatch.element}
}
