package stretched_link

// RootComponent is the link that covers its box.
type RootComponent struct {
	element *HtmlElement
}

// Root renders the stretched link holding children, usually the box's title.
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
func (link *RootComponent) Href(address string) *RootComponent {
	link.element.AddAttribute("href", address)
	return link
}

// External opens the link in a new tab, without giving the new page access
// to this one.
func (link *RootComponent) External() *RootComponent {
	link.element.AddAttribute("target", string(TargetBlank))
	link.element.AddAttribute("rel", string(Noopener)+" "+string(Noreferrer))
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *Comp { return &Comp{El: link.element} }
