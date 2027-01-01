package stretched_link

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is the link that covers its box.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders the stretched link holding children, usually the box's title.
// Place it inside a Box and give it an address with Href.
func Root(children ...components.IsComponent) *RootComponent {
	element := element.A().Element()
	recipe.Part(element, ui.RootPart)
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
	link.element.AddAttribute("target", string(element.TargetBlank))
	link.element.AddAttribute("rel", string(element.Noopener)+" "+string(element.Noreferrer))
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *element.HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *components.Comp { return &components.Comp{El: link.element} }
