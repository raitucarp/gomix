package spinner

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a spinner.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a spinner labelled "Loading".
func Root() *RootComponent {
	spinner := &RootComponent{element: element.Span().Element()}
	recipe.Part(spinner.element, ui.RootPart)
	spinner.element.Role("status")
	spinner.element.AriaTranslation("label", messages.Messages.Loading())
	return spinner
}

// Label names what is loading, for assistive technology.
func (spinner *RootComponent) Label(text string) *RootComponent {
	spinner.element.Aria("label", text)
	return spinner
}

// Size sets the spinner's size.
func (spinner *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(spinner.element, ui.KeySize, string(size))
	return spinner
}

// Palette colours the spinner with a palette. Without one it takes the
// colour of the text around it.
func (spinner *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(spinner.element, palette)
	return spinner
}

// Element returns the spinner's element.
func (spinner *RootComponent) Element() *element.HtmlElement { return spinner.element }

// Component returns the spinner for utility styles.
func (spinner *RootComponent) Component() *components.Comp {
	return &components.Comp{El: spinner.element}
}
