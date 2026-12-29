package listbox

// ItemComponent is one option of a listbox.
type ItemComponent struct {
	value   string
	label   string
	element *HtmlElement
	text    *HtmlElement
}

// Item renders an option. value is what the listbox selects and submits;
// label is what the option shows, and what typing matches.
func Item(value string, label string) *ItemComponent {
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
	return &ItemComponent{value: value, label: label, element: element, text: text}
}

// Description adds a line of secondary text under the label.
func (item *ItemComponent) Description(description string) *ItemComponent {
	line := Span(Text(description)).Element()
	recipe.Part(line, partItemDescription)
	item.text.Children(line)
	return item
}

// Icon shows an icon before the label.
func (item *ItemComponent) Icon(icon IsComponent) *ItemComponent {
	holder := Span(icon.Element()).Element()
	recipe.Part(holder, partItemIcon)
	holder.Aria("hidden", "true")
	item.element.GetNode().InsertBefore(holder.GetNode(), item.text.GetNode())
	return item
}

// Disabled shows the option but keeps it from being highlighted or chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// render shows whether the option is selected, for the first paint.
func (item *ItemComponent) render(selected bool) {
	if selected {
		item.element.Aria("selected", "true")
		item.element.AddAttributeBool("data-selected")
	} else {
		item.element.Aria("selected", "false")
		item.element.RemoveAttribute("data-selected")
	}
}

// Element returns the option's element.
func (item *ItemComponent) Element() *HtmlElement { return item.element }
