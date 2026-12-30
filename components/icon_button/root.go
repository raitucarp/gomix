package icon_button

// RootComponent is an icon button.
type RootComponent struct {
	button *ButtonRootComponent
}

// Root renders a button showing icon, named label for assistive
// technology: any icon of an icon module (LuSearch()) or a glyph
// (RenderGlyph(GlyphSearch)).
func Root(label string, icon IsComponent) *RootComponent {
	button := Button(icon)
	button.Element().AddAttributeBool("data-icon-only")
	button.Element().Aria("label", label)
	return &RootComponent{button: button}
}

// Label renames the button for assistive technology.
func (icon *RootComponent) Label(label string) *RootComponent {
	icon.button.Element().Aria("label", label)
	return icon
}

// Variant sets the button's look.
func (icon *RootComponent) Variant(variant Variant) *RootComponent {
	icon.button.Variant(ButtonVariant(variant))
	return icon
}

// Size sets the button's size.
func (icon *RootComponent) Size(size Size) *RootComponent {
	icon.button.Size(ButtonSize(size))
	return icon
}

// Palette sets the button's colours.
func (icon *RootComponent) Palette(palette Palette) *RootComponent {
	icon.button.Palette(palette)
	return icon
}

// Element returns the button's element.
func (icon *RootComponent) Element() *HtmlElement { return icon.button.Element() }

// Component returns the button for utility styles.
func (icon *RootComponent) Component() *Comp { return icon.button.Component() }
