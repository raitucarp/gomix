package call_to_action

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/ui"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is a call to action.
type RootComponent struct {
	element *element.HtmlElement
}

// Root renders a call to action of parts: a Title, a Description and
// Actions. The title and description stand together, the actions after
// them: under them when centered, beside them in LayoutSplit.
func Root(parts ...components.IsComponent) *RootComponent {
	theElement := element.Section().Element()
	recipe.Part(theElement, ui.RootPart)
	content := element.Div().Element()
	recipe.Part(content, partContent)
	theElement.Children(content)
	for _, part := range parts {
		if actions, isActions := part.(*ActionsComponent); isActions {
			theElement.Children(actions.element)
			continue
		}
		content.Children(part.Element())
	}
	return &RootComponent{element: theElement}
}

// Variant sets the band's look.
func (band *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(band.element, ui.KeyVariant, string(variant))
	return band
}

// Layout sets how the text and the actions are arranged.
func (band *RootComponent) Layout(layout Layout) *RootComponent {
	recipe.Set(band.element, KeyLayout, string(layout))
	return band
}

// Palette sets the band's colours.
func (band *RootComponent) Palette(palette ui.Palette) *RootComponent {
	ui.SetPalette(band.element, palette)
	return band
}

// Element returns the band's element.
func (band *RootComponent) Element() *element.HtmlElement { return band.element }

// Component returns the band for utility styles.
func (band *RootComponent) Component() *components.Comp { return &components.Comp{El: band.element} }

// part renders children inside element, marked as name.
func part(theElement *element.HtmlElement, name string, children []components.IsComponent) *element.HtmlElement {
	recipe.Part(theElement, name)
	for _, child := range children {
		theElement.Children(child.Element())
	}
	return theElement
}
