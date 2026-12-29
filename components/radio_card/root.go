package radio_card

// RootComponent is one radio card.
type RootComponent struct {
	element   *HtmlElement
	input     *HtmlElement
	indicator *HtmlElement
}

// Root renders a card around its children: a Label, a Description, any
// other content such as an icon, and an Addon footer. Put cards in a
// Group, which names them so that one is selected at a time.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	element.ChangeTagName("label")
	recipe.Part(element, partItem)

	input := Input().Element()
	input.AddAttribute("type", "radio")
	recipe.Part(input, partInput)
	content := Div().Element()
	recipe.Part(content, partContent)
	dot := GlyphRender(Disc)
	recipe.Part(dot, partDot)
	indicator := Span(dot).Element()
	recipe.Part(indicator, partIndicator)
	control := Div(content, indicator).Element()
	recipe.Part(control, partControl)
	element.Children(input, control)

	for _, child := range children {
		if addon, isAddon := child.(*AddonComponent); isAddon {
			element.Children(addon.element)
		} else {
			content.Children(child.Element())
		}
	}
	return &RootComponent{element: element, input: input, indicator: indicator}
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
func (card *RootComponent) Id(identifier string) *RootComponent {
	card.input.AddAttribute("id", identifier)
	return card
}

// Disabled disables this card: it is dimmed and skipped by the arrow keys.
func (card *RootComponent) Disabled() *RootComponent {
	card.input.AddAttributeBool("disabled")
	card.element.AddAttributeBool("data-disabled")
	return card
}

// Element returns the card's element.
func (card *RootComponent) Element() *HtmlElement { return card.element }
