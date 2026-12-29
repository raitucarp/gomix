package selectbox

// ItemComponent is one option of a select. It renders twice: as an option
// of the native select, showing its label, and as an option of the
// scripted picker, which can also show an icon and a description.
type ItemComponent struct {
	value   string
	label   string
	rich    bool
	option  *HtmlElement
	element *HtmlElement
	text    *HtmlElement
}

// Item renders an option. value is what the select submits; label is what
// the option shows, and what typing matches.
func Item(value string, label string) *ItemComponent {
	option := Option(Text(label)).Value(value).Element()
	recipe.Part(option, partNativeOption)

	element := Div().Element()
	recipe.Part(element, partItem)
	element.Role("option")
	element.AddAttribute("data-option", "")
	element.AddAttribute("data-value", value)
	element.AddAttribute("data-label", label)
	element.Aria("selected", "false")
	optionBinding.Apply(element)

	text := Span(Text(label)).Element()
	recipe.Part(text, partItemText)
	indicator := GlyphRender(GlyphCheck)
	recipe.Part(indicator, partItemIndicator)
	element.Children(text, indicator)
	return &ItemComponent{value: value, label: label, option: option, element: element, text: text}
}

// Description adds a line of secondary text under the label. Only the
// scripted picker can show it, so the select uses that picker.
func (item *ItemComponent) Description(description string) *ItemComponent {
	line := Span(Text(description)).Element()
	recipe.Part(line, partItemDescription)
	item.text.Children(line)
	item.rich = true
	return item
}

// Icon shows an icon before the label. Only the scripted picker can show
// it, so the select uses that picker.
func (item *ItemComponent) Icon(icon IsComponent) *ItemComponent {
	holder := Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.element.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	item.rich = true
	return item
}

// Disabled shows the option but keeps it from being chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.option.AddAttributeBool("disabled")
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// render shows whether the option is selected, for the first paint.
func (item *ItemComponent) render(selected bool) {
	if selected {
		item.option.AddAttributeBool("selected")
		item.element.Aria("selected", "true")
		item.element.AddAttributeBool("data-selected")
	} else {
		item.option.RemoveAttribute("selected")
		item.element.Aria("selected", "false")
		item.element.RemoveAttribute("data-selected")
	}
}

// Element returns the option of the scripted picker.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
