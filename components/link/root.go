package link

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
	"github.com/raitucarp/gomix/i18n"
)

// RootComponent is a hyperlink.
type RootComponent struct {
	element  *element.HtmlElement
	external bool
}

// Root renders a link holding children. Give it an address with Href.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.A().Element()
	recipe.Part(element, ui.RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Href sets the address the link goes to.
func (link *RootComponent) Href(address string) *RootComponent {
	link.element.AddAttribute("href", address)
	return link
}

// External opens the link in a new tab, without giving the new page access
// to this one, and marks it as leaving the site: a glyph for sighted
// readers and a hidden note for assistive technology.
func (link *RootComponent) External() *RootComponent {
	if link.external {
		return link
	}
	link.external = true
	link.element.AddAttribute("target", string(element.TargetBlank))
	link.element.AddAttribute("rel", string(element.Noopener)+" "+string(element.Noreferrer))

	indicator := glyph.Render(glyph.ExternalLink)
	recipe.Part(indicator, partExternalIndicator)
	hint := element.Span(element.Text(externalHint)).Element()
	recipe.Part(hint, partExternalHint)
	link.element.Children(indicator, hint)
	return link
}

// Language says the link goes to a page in language, as a language
// switcher's links do: hreflang tells browsers and search engines, lang
// lets a screen reader say the link's own words, such as "Bahasa
// Indonesia", in that language, and a page in another language leaves the
// address as it is instead of pointing it at its own language.
func (link *RootComponent) Language(language i18n.Language) *RootComponent {
	link.element.AddAttribute("hreflang", string(language))
	link.element.Lang(element.LanguageCode(language))
	return link
}

// Current marks the link as pointing at the page being shown, as in a
// navigation bar.
func (link *RootComponent) Current() *RootComponent {
	link.element.Aria("current", "page")
	return link
}

// Variant sets the link's look.
func (link *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(link.element, ui.KeyVariant, string(variant))
	return link
}

// Palette sets the link's colour.
func (link *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(link.element, palette)
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *element.HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *components.Comp { return &components.Comp{El: link.element} }
