package radio_card

import (
	"github.com/raitucarp/gomix/components"
	"github.com/raitucarp/gomix/components/internal/glyph"
	"github.com/raitucarp/gomix/element"
)

// RootComponent is one radio card.
type RootComponent struct {
	element   *element.HtmlElement
	input     *element.HtmlElement
	indicator *element.HtmlElement
}

// Root renders a card around its children: a Label, a Description, any
// other content such as an icon, and an Addon footer. Put cards in a
// Group, which names them so that one is selected at a time.
func Root(children ...components.IsComponent) *RootComponent {
	theElement := element.Div().Element()
	theElement.ChangeTagName("label")
	recipe.Part(theElement, partItem)

	input := element.Input().Element()
	input.AddAttribute("type", "radio")
	recipe.Part(input, partInput)
	content := element.Div().Element()
	recipe.Part(content, partContent)
	dot := glyph.Render(glyph.Disc)
	recipe.Part(dot, partDot)
	indicator := element.Span(dot).Element()
	recipe.Part(indicator, partIndicator)
	control := element.Div(content, indicator).Element()
	recipe.Part(control, partControl)
	theElement.Children(input, control)

	for _, child := range children {
		if addon, isAddon := child.(*AddonComponent); isAddon {
			theElement.Children(addon.element)
		} else {
			content.Children(child.Element())
		}
	}
	return &RootComponent{element: theElement, input: input, indicator: indicator}
}

// Value sets the value submitted while this card is selected.
func (card *RootComponent) Value(value string) *RootComponent {
	card.input.AddAttribute("value", value)
	return card
}

// Checked selects this card when the page loads.
func (card *RootComponent) Checked() *RootComponent {
	card.input.AddAttributeBool("checked")
	return card
}

// Id sets the id of the card's radio input.
func (card *RootComponent) Id(identifier element.ElementIdentifier) *RootComponent {
	card.input.AddAttribute("id", string(identifier))
	return card
}

// Disabled disables this card: it is dimmed and skipped by the arrow keys.
func (card *RootComponent) Disabled() *RootComponent {
	card.input.AddAttributeBool("disabled")
	card.element.AddAttributeBool("data-disabled")
	return card
}

// Element returns the card's element.
func (card *RootComponent) Element() *element.HtmlElement { return card.element }
