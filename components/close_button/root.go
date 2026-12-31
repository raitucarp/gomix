package close_button

// RootComponent is a close button.
type RootComponent struct {
	button *IconButtonRootComponent
}

// Root renders a close button labelled "Close".
func Root() *RootComponent {
	button := IconButton("", RenderGlyph(GlyphClose)).Variant(IconButtonGhost)
	button.Element().AriaTranslation("label", Messages.Close())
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
	closeButton.button.Variant(IconButtonVariant(variant))
	return closeButton
}

// Size sets the button's size.
func (closeButton *RootComponent) Size(size Size) *RootComponent {
	closeButton.button.Size(IconButtonSize(size))
	return closeButton
}

// Palette sets the button's colours.
func (closeButton *RootComponent) Palette(palette Palette) *RootComponent {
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
	closeButton.button.Command(IconButtonCommand(command))
	return closeButton
}

// Element returns the button's element.
func (closeButton *RootComponent) Element() *HtmlElement { return closeButton.button.Element() }

// Component returns the button for utility styles.
func (closeButton *RootComponent) Component() *Comp { return closeButton.button.Component() }
