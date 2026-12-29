package radio

// RootComponent is one radio with its label.
type RootComponent struct {
	element *HtmlElement
	input   *HtmlElement
}

// Root renders a radio labelled by its children. Put radios in a Group,
// which names them so that one is selected at a time.
func Root(children ...IsComponent) *RootComponent {
	element := Div().Element()
	element.ChangeTagName("label")
	recipe.Part(element, partItem)

	input := Input().Element()
	input.AddAttribute("type", "radio")
	recipe.Part(input, partInput)
	indicator := GlyphRender(Disc)
	recipe.Part(indicator, partIndicator)
	control := Span(input, indicator).Element()
	recipe.Part(control, partControl)
	element.Children(control)

	if len(children) > 0 {
		label := Span().Element()
		recipe.Part(label, partLabel)
		for _, child := range children {
			label.Children(child.Element())
		}
		element.Children(label)
	}
	return &RootComponent{element: element, input: input}
}

// Value sets the value submitted while this radio is selected.
func (radio *RootComponent) Value(value string) *RootComponent {
	radio.input.AddAttribute("value", value)
	return radio
}

// Checked selects this radio when the page loads.
func (radio *RootComponent) Checked() *RootComponent {
	radio.input.AddAttributeBool("checked")
	return radio
}

// Id sets the id of the radio input.
func (radio *RootComponent) Id(identifier string) *RootComponent {
	radio.input.AddAttribute("id", identifier)
	return radio
}

// Disabled disables this radio: it is dimmed and skipped by the arrow
// keys.
func (radio *RootComponent) Disabled() *RootComponent {
	radio.input.AddAttributeBool("disabled")
	radio.element.AddAttributeBool("data-disabled")
	return radio
}

// Element returns the radio's element.
func (radio *RootComponent) Element() *HtmlElement { return radio.element }
