package icon_button

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/button"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is an icon button.
type RootComponent struct {
	button *button.RootComponent
}

// Root renders a button showing icon, named label for assistive
// technology: any icon of an icon module (LuSearch()) or a glyph
// (RenderGlyph(GlyphSearch)).
func Root(label string, icon components.IsComponent) *RootComponent {
	button := button.Root(icon)
	button.Element().AddAttributeBool("data-icon-only")
	button.Element().Aria("label", label)
	return &RootComponent{button: button}
}

// Label renames the button for assistive technology.
func (icon *RootComponent) Label(label string) *RootComponent {
	icon.button.Element().Aria("label", label)
	return icon
}

// LabelTranslation names the button for assistive technology, said in the
// page's language.
func (icon *RootComponent) LabelTranslation(phrase i18n.Phrase) *RootComponent {
	icon.button.Element().AriaTranslation("label", phrase)
	return icon
}

// Variant sets the button's look.
func (icon *RootComponent) Variant(variant Variant) *RootComponent {
	icon.button.Variant(button.Variant(variant))
	return icon
}

// Size sets the button's size.
func (icon *RootComponent) Size(size Size) *RootComponent {
	icon.button.Size(button.Size(size))
	return icon
}

// Palette sets the button's colours.
func (icon *RootComponent) Palette(palette ui.Palette) *RootComponent {
	icon.button.Palette(palette)
	return icon
}

// Element returns the button's element.
func (icon *RootComponent) Element() *element.HtmlElement { return icon.button.Element() }

// Component returns the button for utility styles.
func (icon *RootComponent) Component() *components.Comp { return icon.button.Component() }
