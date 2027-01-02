package icon

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is an icon: the svg element itself, styled by the recipe.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders icon, any component that renders an svg element, such as an
// icons.IsIcon from a gomix icon module. The icon is decorative: hidden
// from assistive technology until Label names it.
func Root(icon components.IsComponent) *RootComponent {
	return decorate(icon.Element())
}

// Glyph renders one of the glyphs components draw, such as GlyphCheck or
// GlyphSpinner, as an icon. It follows any replacement made with
// ReplaceGlyph.
func Glyph(name ui.GlyphName) *RootComponent {
	return decorate(glyph.Render(name))
}

// decorate makes element an icon.
func decorate(tag *element.HtmlElement) *RootComponent {
	recipe.Part(tag, ui.RootPart)
	tag.AriaHidden(true)
	return &RootComponent{element: tag}
}

// Label makes the icon meaningful on its own, such as a warning sign with
// no text next to it: it is announced as an image named text. A labelled
// icon keeps its svg, even when FromStylesheet asked otherwise.
func (icon *RootComponent) Label(text string) *RootComponent {
	icon.element.RemoveAttribute(components.StylesheetDrawingAttribute)
	icon.element.RemoveAttribute("aria-hidden")
	icon.element.RoleImage()
	icon.element.AriaLabel(text)
	return icon
}

// Size sets the icon's size.
func (icon *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(icon.element, ui.KeySize, string(size))
	return icon
}

// Color sets the colour the icon is drawn in.
func (icon *RootComponent) Color(color Color) *RootComponent {
	recipe.Set(icon.element, keyColor, string(color))
	return icon
}

// Palette draws the icon in the text colour of palette.
func (icon *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(icon.element, palette)
	return icon.Color(ColorPalette)
}

// Rotate turns the icon.
func (icon *RootComponent) Rotate(rotation Rotation) *RootComponent {
	recipe.Set(icon.element, keyRotate, string(rotation))
	return icon
}

// Flip mirrors the icon.
func (icon *RootComponent) Flip(flip Flip) *RootComponent {
	recipe.Set(icon.element, keyFlip, string(flip))
	return icon
}

// Spin turns the icon continuously, as a loading indicator does, unless the
// reader prefers reduced motion.
func (icon *RootComponent) Spin() *RootComponent {
	icon.element.AddAttributeBool("data-spin")
	return icon
}

// Element returns the icon's svg element.
func (icon *RootComponent) Element() *element.HtmlElement { return icon.element }

// Component returns the icon for utility styles.
func (icon *RootComponent) Component() *components.Comp { return &components.Comp{El: icon.element} }
