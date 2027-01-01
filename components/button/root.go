package button

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a button.
type RootComponent struct {
	element          *element.HtmlElement
	children         []components.IsComponent
	startIcon        components.IsComponent
	endIcon          components.IsComponent
	buttonType       Type
	href             string
	link             bool
	disabled         bool
	loading          bool
	loadingText      string
	spinnerPlacement SpinnerPlacement
}

// Root renders a button holding children, usually its label.
func Root(children ...components.IsComponent) *RootComponent {
	button := &RootComponent{
		element:          element.Button().Element(),
		children:         children,
		buttonType:       TypeButton,
		spinnerPlacement: SpinnerPlacementStart,
	}
	recipe.Part(button.element, ui.RootPart)
	button.render()
	return button
}

// Variant sets the button's look.
func (button *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(button.element, ui.KeyVariant, string(variant))
	return button
}

// Size sets the button's size.
func (button *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(button.element, ui.KeySize, string(size))
	return button
}

// Palette sets the button's colours.
func (button *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(button.element, palette)
	return button
}

// Element returns the button's element.
func (button *RootComponent) Element() *element.HtmlElement { return button.element }

// Component returns the button for utility styles.
func (button *RootComponent) Component() *components.Comp {
	return &components.Comp{El: button.element}
}
