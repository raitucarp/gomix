package combobox

import "strings"

// ItemComponent is one option of a combobox.
type ItemComponent struct {
	value   string
	label   string
	element *HtmlElement
	text    *HtmlElement
}

// Item renders an option. value is what the combobox submits; label is
// what the option shows, what typing matches and what fills the input once
// chosen. A server answering a Remote combobox renders its options with
// Item too.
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

// Keywords are other words that find the option, such as "Holland" for
// the Netherlands.
func (item *ItemComponent) Keywords(keywords ...string) *ItemComponent {
	item.element.AddAttribute("data-keywords", strings.Join(keywords, " "))
	return item
}

// Disabled shows the option but keeps it from being highlighted or chosen.
func (item *ItemComponent) Disabled() *ItemComponent {
	item.element.Aria("disabled", "true")
	item.element.AddAttributeBool("data-disabled")
	return item
}

// render shows whether the option is chosen, for the first paint.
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
