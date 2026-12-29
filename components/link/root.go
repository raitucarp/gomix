package link

// RootComponent is a hyperlink.
type RootComponent struct {
	element  *HtmlElement
	external bool
}

// Root renders a link holding children. Give it an address with Href.
func Root(children ...IsComponent) *RootComponent {
	element := A().Element()
	recipe.Part(element, RootPart)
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
	link.element.AddAttribute("target", string(TargetBlank))
	link.element.AddAttribute("rel", string(Noopener)+" "+string(Noreferrer))

	indicator := GlyphRender(ExternalLink)
	recipe.Part(indicator, partExternalIndicator)
	hint := Span(Text(externalHint)).Element()
	recipe.Part(hint, partExternalHint)
	link.element.Children(indicator, hint)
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
	recipe.Set(link.element, KeyVariant, string(variant))
	return link
}

// Palette sets the link's colour.
func (link *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(link.element, palette)
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *Comp { return &Comp{El: link.element} }
