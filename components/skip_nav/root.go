package skipnav

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/messages"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is the skip link.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders the skip link, labelled by children or, without children,
// by "Skip to content". Put it first in the page body.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.A().Element()
	recipe.Part(theElement, ui.RootPart)
	theElement.AddAttribute("href", "#"+DefaultTarget)
	if len(children) == 0 {
		children = []components.IsComponent{element.Translation(messages.Messages.SkipToContent())}
	}
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return &RootComponent{element: theElement}
}

// Target moves focus to the content with the given id instead of the
// default one.
func (link *RootComponent) Target(id string) *RootComponent {
	link.element.AddAttribute("href", "#"+id)
	return link
}

// Palette sets the colours the link shows when it has focus.
func (link *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(link.element, palette)
	return link
}

// Element returns the link's element.
func (link *RootComponent) Element() *element.HtmlElement { return link.element }

// Component returns the link for utility styles.
func (link *RootComponent) Component() *components.Comp { return &components.Comp{El: link.element} }
