package link_overlay

// RootComponent is the link that covers its box.
type RootComponent struct {
	element *HtmlElement
}

// Root renders the overlay link holding children, usually the box's title.
// Place it inside a Box and give it an address with Href.
func Root(children ...IsComponent) *RootComponent {
	element := A().Element()
	recipe.Part(element, RootPart)
	for _, child := range children {
		element.Children(child.Element())
	}
	return &RootComponent{element: element}
}

// Href sets the address the link, and so the whole box, goes to.
func (overlay *RootComponent) Href(address string) *RootComponent {
	overlay.element.AddAttribute("href", address)
	return overlay
}

// External opens the link in a new tab, without giving the new page access
// to this one.
func (overlay *RootComponent) External() *RootComponent {
	overlay.element.AddAttribute("target", string(TargetBlank))
	overlay.element.AddAttribute("rel", string(Noopener)+" "+string(Noreferrer))
	return overlay
}

// Element returns the link's element.
func (overlay *RootComponent) Element() *HtmlElement { return overlay.element }

// Component returns the link for utility styles.
func (overlay *RootComponent) Component() *Comp { return &Comp{El: overlay.element} }
