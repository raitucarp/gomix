package checkbox_card

// RootComponent is a checkbox card.
type RootComponent struct {
	element   *HtmlElement
	input     *HtmlElement
	indicator *HtmlElement
}

// Root renders a card around its children: a Label, a Description, any
// other content such as an icon, and an Addon footer. The card toggles a
// checkbox submitted with its form.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	element.ChangeTagName("label")
	recipe.Part(element, RootPart)

	input := Input().Element()
	input.AddAttribute("type", "checkbox")
	recipe.Part(input, partInput)
	content := Div().Element()
	recipe.Part(content, partContent)
	check := GlyphRender(GlyphCheck)
	recipe.Part(check, partCheck)
	indicator := Span(check).Element()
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

// Name sets the name the value is submitted under.
func (card *RootComponent) Name(name string) *RootComponent {
	card.input.AddAttribute("name", name)
	return card
}

// Value sets the value submitted while the card is selected; it is "on"
// when not set.
func (card *RootComponent) Value(value string) *RootComponent {
	card.input.AddAttribute("value", value)
	return card
}

// Checked selects the card when the page loads.
func (card *RootComponent) Checked() *RootComponent {
	card.input.AddAttributeBool("checked")
	return card
}

// HideIndicator leaves out the check box in the card's corner; the card's
// colours alone show that it is selected.
func (card *RootComponent) HideIndicator() *RootComponent {
	card.indicator.AddAttributeBool("hidden")
	return card
}

// Id sets the id of the card's checkbox input.
func (card *RootComponent) Id(identifier string) *RootComponent {
	card.input.AddAttribute("id", identifier)
	return card
}

// Required makes the form refuse to submit until the card is selected.
func (card *RootComponent) Required() *RootComponent {
	card.input.AddAttributeBool("required")
	return card
}

// Disabled disables the card: it is dimmed, cannot be focused and is not
// submitted.
func (card *RootComponent) Disabled() *RootComponent {
	card.input.AddAttributeBool("disabled")
	card.element.AddAttributeBool("data-disabled")
	return card
}

// ReadOnly keeps the card in its state while still submitting it.
func (card *RootComponent) ReadOnly() *RootComponent {
	CheckableReadOnly(card.input)
	card.element.AddAttributeBool("data-readonly")
	return card
}

// Invalid marks the card as wrong: its border turns red and assistive
// technology announces it.
func (card *RootComponent) Invalid() *RootComponent {
	card.input.Aria("invalid", "true")
	card.element.AddAttributeBool("data-invalid")
	return card
}

// Variant sets the card's look.
func (card *RootComponent) Variant(variant Variant) *RootComponent {
	recipe.Set(card.element, KeyVariant, string(variant))
	return card
}

// Size sets the card's padding and text size.
func (card *RootComponent) Size(size Size) *RootComponent {
	recipe.Set(card.element, KeySize, string(size))
	return card
}

// Palette sets the colour of the selected card and the focus ring.
func (card *RootComponent) Palette(palette Palette) *RootComponent {
	SetPalette(card.element, palette)
	return card
}

// Element returns the card's element.
func (card *RootComponent) Element() *HtmlElement { return card.element }

// Component returns the card for utility styles.
func (card *RootComponent) Component() *Comp { return &Comp{El: card.element} }
