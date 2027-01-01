package close_button

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/icon_button"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a close button.
type RootComponent struct {
	button *icon_button.RootComponent
}

// Root renders a close button labelled "Close".
func Root() *RootComponent {
	button := icon_button.Root("", ui.RenderGlyph(ui.GlyphClose)).Variant(icon_button.Ghost)
	button.Element().AriaTranslation("label", messages.Messages.Close())
	return &RootComponent{button: button}
}

// Label renames the button for assistive technology, e.g. "Close
// settings".
func (closeButton *RootComponent) Label(label string) *RootComponent {
	closeButton.button.Label(label)
	return closeButton
}

// Variant sets the button's look.
func (closeButton *RootComponent) Variant(variant Variant) *RootComponent {
	closeButton.button.Variant(icon_button.Variant(variant))
	return closeButton
}

// Size sets the button's size.
func (closeButton *RootComponent) Size(size Size) *RootComponent {
	closeButton.button.Size(icon_button.Size(size))
	return closeButton
}

// Palette sets the button's colours.
func (closeButton *RootComponent) Palette(palette ui.Palette) *RootComponent {
	closeButton.button.Palette(palette)
	return closeButton
}

// Disabled keeps the button from being used.
func (closeButton *RootComponent) Disabled() *RootComponent {
	closeButton.button.Disabled()
	return closeButton
}

// CommandFor makes the button close the element with the id target, as
// Command says; CommandClose closes a dialog.
func (closeButton *RootComponent) CommandFor(target string) *RootComponent {
	closeButton.button.CommandFor(target)
	return closeButton
}

// Command sets how the button closes its CommandFor target.
func (closeButton *RootComponent) Command(command Command) *RootComponent {
	closeButton.button.Command(icon_button.Command(command))
	return closeButton
}

// Element returns the button's element.
func (closeButton *RootComponent) Element() *element.HtmlElement { return closeButton.button.Element() }

// Component returns the button for utility styles.
func (closeButton *RootComponent) Component() *components.Comp { return closeButton.button.Component() }
