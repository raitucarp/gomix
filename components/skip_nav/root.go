package skipnav

// RootComponent is the skip link.
type RootComponent struct {
	element *HtmlElement
}

// Root renders the skip link, labelled by children or, without children,
// by "Skip to content". Put it first in the page body.
func Root(children ...IsComponent) *RootComponent {
	element := A().Element()
	recipe.Part(element, RootPart)
	element.AddAttribute("href", "#"+DefaultTarget)
	if len(children) == 0 {
		children = []IsComponent{Translation(Messages.SkipToContent())}
	}
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Target moves focus to the content with the given id instead of the
// default one.
func (link *RootComponent) Target(id string) *RootComponent {
	link.element.AddAttribute("href", "#"+id)
	return link
}

// Palette sets the colours the link shows when it has focus.
func (link *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(link.element, palette)
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *Comp { return &Comp{El: link.element} }
