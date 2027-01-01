package avatar

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is an avatar.
type RootComponent struct {
	element  *element.HtmlElement
	fallback *element.HtmlElement
	name     string
}

// Root renders the avatar of the person or organisation called name, with
// their initials as its fallback. An empty name shows a figure icon
// instead.
func Root(name string) *RootComponent {
	avatar := &RootComponent{element: element.Span().Element(), fallback: element.Span().Element(), name: name}
	recipe.Part(avatar.element, ui.RootPart)
	recipe.Part(avatar.fallback, partFallback)
	avatar.fallback.AddAttribute("aria-hidden", "true")
	avatar.element.Children(avatar.fallback)

	if initials := Initials(name); initials != "" {
		avatar.element.Role("img")
		avatar.element.Aria("label", name)
		avatar.fallback.Children(element.Text(initials))
	} else {
		avatar.element.AddAttribute("aria-hidden", "true")
		avatar.fallback.Children(glyph.Render(glyph.User))
	}
	return avatar
}

// Image draws the picture at source over the initials, which keep showing
// while it loads and if it fails to load: the avatar is then marked
// data-state="error" and the picture hidden. The picture loads lazily.
func (avatar *RootComponent) Image(source string) *RootComponent {
	picture := element.Img().Src(source).Alt("").Loading(element.LoadingLazy).Element()
	picture.AddAttribute("decoding", "async")
	recipe.Part(picture, partImage)
	avatar.element.Children(picture)
	return avatar
}

// Icon shows icon in place of the initials, such as a building for an
// organisation.
func (avatar *RootComponent) Icon(icon components.IsComponent) *RootComponent {
	element := icon.Element()
	element.AddAttribute("aria-hidden", "true")
	fallback := avatar.fallback.GetNode()
	for fallback.FirstChild != nil {
		fallback.RemoveChild(fallback.FirstChild)
	}
	avatar.fallback.Children(element)
	return avatar
}

// Status shows the person's availability as a dot on the avatar's edge,
// and adds it to the avatar's name for assistive technology.
func (avatar *RootComponent) Status(status Status) *RootComponent {
	dot := element.Span().Element()
	recipe.Part(dot, partStatus)
	dot.AddAttribute("data-status", string(status))
	avatar.element.Children(dot)
	if avatar.name != "" {
		avatar.element.Aria("label", avatar.name+" ("+string(status)+")")
	}
	return avatar
}

// Variant sets the look of the avatar's fallback.
func (avatar *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(avatar.element, ui.KeyVariant, string(variant))
	return avatar
}

// Size sets the avatar's size.
func (avatar *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(avatar.element, ui.KeySize, string(size))
	return avatar
}

// Shape sets the avatar's outline.
func (avatar *RootComponent) Shape(shape Shape) *RootComponent {
	recipe.Set(avatar.element, keyShape, string(shape))
	return avatar
}

// Palette sets the colours of the avatar's fallback.
func (avatar *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(avatar.element, palette)
	return avatar
}

// PaletteFromName picks the avatar's palette from its name, so that each
// person keeps the same colour on every page.
func (avatar *RootComponent) PaletteFromName() *RootComponent {
	return avatar.Palette(paletteOf(avatar.name))
}

// Element returns the avatar's element.
func (avatar *RootComponent) Element() *element.HtmlElement { return avatar.element }

// Component returns the avatar for utility styles.
func (avatar *RootComponent) Component() *components.Comp {
	return &components.Comp{El: avatar.element}
}
