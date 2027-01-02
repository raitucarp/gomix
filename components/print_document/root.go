package print_document

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a document laid out for printing.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a document that prints on upright pages with normal
// margins and the addresses of its links written out. Navigation, search,
// toolbars, buttons and ScreenOnly parts inside it are left off the paper.
func Root(children ...components.IsComponent) *RootComponent {
	tag := element.Div().Element()
	recipe.Part(tag, ui.RootPart)
	for _, child := range children {
		tag.Children(child.Element())
	}
	return &RootComponent{element: tag}
}

// Margin sets the space round the content of every printed page.
func (document *RootComponent) Margin(margin Margin) *RootComponent {
	recipe.Set(document.element, keyMargin, string(margin))
	return document
}

// Orientation sets which way round the paper is printed.
func (document *RootComponent) Orientation(orientation Orientation) *RootComponent {
	recipe.Set(document.element, ui.KeyOrientation, string(orientation))
	return document
}

// HideLinkAddresses prints links as their text alone, for a document whose
// links mean nothing on paper.
func (document *RootComponent) HideLinkAddresses() *RootComponent {
	recipe.Set(document.element, keyLinkAddresses, hideAddresses)
	return document
}

// Element returns the document's element.
func (document *RootComponent) Element() *element.HtmlElement { return document.element }

// Component returns the document for utility styles.
func (document *RootComponent) Component() *components.Comp {
	return &components.Comp{El: document.element}
}
